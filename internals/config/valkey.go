package conf

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewValkeyClient(valkeyAddress, valkeyPassword, valkeyDB string) (*redis.Client, error) {
	if valkeyAddress == "" {
		return nil, errors.New("ValkeyAdress is empty.")
	}

	valkeyDBint, err := strconv.Atoi(valkeyDB)
	if err != nil {
		return nil, errors.New("required int value within valkeyDB")
	}
	client := redis.NewClient(&redis.Options{
		Addr:     valkeyAddress,
		Password: valkeyPassword,
		DB:       valkeyDBint,
	})

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("FATAL:valkey connection cant be established:%v", err)
	}

	return client, nil
}
