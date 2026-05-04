package booking

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const defaultHoldTTL = 2 * time.Minute

type RedisStore struct {
	rdb *redis.Client
}

func NewRedisStore(rdb *redis.Client) *RedisStore {
	return &RedisStore{
		rdb: rdb,
	}
}

func sessionKey(id string) string {
	return fmt.Sprintf("session:%s", id)
}

func (s *RedisStore) Book(b Booking) (Booking, error) {
	session, err := s.hold(b)
	if err != nil {
		return Booking{}, err
	}

	return session, nil
}

func (s *RedisStore) ConfirmBooking(sessionID string) error {
	return s.confirm(sessionID)
}

func (s *RedisStore) DeleteBooking(sessionID string) error {
	return s.delete(sessionID)
}

func (s *RedisStore) ListBookings(movieID string) []Booking {
	pattern := fmt.Sprintf("seat:%s:*", movieID)
	var sessions []Booking

	ctx := context.Background()

	iter := s.rdb.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		val, err := s.rdb.Get(ctx, iter.Val()).Result()
		if err != nil {
			continue
		}

		session, err := parseSession(val)
		if err != nil {
			continue
		}
		sessions = append(sessions, session)
	}

	return sessions
}

func (s *RedisStore) hold(b Booking) (Booking, error) {
	id := uuid.New().String()
	now := time.Now()
	ctx := context.Background()
	key := fmt.Sprintf("seat:%s:%s", b.MovieID, b.SeatID)
	b.ID = id
	val, _ := json.Marshal(b)

	res := s.rdb.SetArgs(ctx, key, val, redis.SetArgs{
		Mode: "NX",
		TTL:  defaultHoldTTL,
	})
	ok := res.Val() == "OK"
	if !ok {
		return Booking{}, ErrSeatAlreadyBooked
	}

	s.rdb.Set(ctx, sessionKey(id), key, defaultHoldTTL)

	return Booking{
		ID:        id,
		MovieID:   b.MovieID,
		SeatID:    b.SeatID,
		UserID:    b.UserID,
		Status:    "held",
		ExpiresAt: now.Add(defaultHoldTTL),
	}, nil
}

func (s *RedisStore) delete(sessionID string) error {
	ctx := context.Background()
	seatKey, err := s.rdb.Get(ctx, sessionKey(sessionID)).Result()
	if err != nil {
		return err
	}

	_, err = s.rdb.Del(ctx, seatKey).Result()
	if err != nil {
		return err
	}
	return nil
}

func (s *RedisStore) confirm(sessionID string) error {
	ctx := context.Background()
	seatKey, err := s.rdb.Get(ctx, sessionKey(sessionID)).Result()
	if err != nil {
		return err
	}

	val, err := s.rdb.Get(ctx, seatKey).Result()
	if err != nil {
		return err
	}
	var booking Booking
	json.Unmarshal([]byte(val), &booking)

	booking.Status = "confirmed"

	updated, err := json.Marshal(booking)
	if err != nil {
		return err
	}

	s.rdb.Set(ctx, seatKey, updated, 0)
	return nil
}

func parseSession(val string) (Booking, error) {
	var data Booking
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return Booking{}, err
	}

	return Booking{
		ID:      data.ID,
		MovieID: data.MovieID,
		SeatID:  data.SeatID,
		UserID:  data.UserID,
		Status:  data.Status,
	}, nil
}
