package repository_test

import (
	"context"
	"math/rand"
	"route256/cart/internal/domain/cart/repository"
	"route256/cart/internal/domain/model"
	"testing"
	"time"
)

func BenchmarkInMemoryRepository_AddItem(b *testing.B) {
	r := repository.NewInMemoryRepository()
	ctx := context.Background()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = r.AddItem(ctx, model.Item{
			UserID: 1,
			SkuID:  uint64(i%1000 + 1),
			Count:  1,
		})
	}
}

func BenchmarkInMemoryRepository_AddItem_Parallel(b *testing.B) {
	r := repository.NewInMemoryRepository()
	ctx := context.Background()

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		rnd := rand.New(rand.NewSource(time.Now().UnixNano())) //nolint:gosec
		for pb.Next() {
			_ = r.AddItem(ctx, model.Item{
				UserID: uint64(rnd.Intn(100) + 1),
				SkuID:  uint64(rnd.Intn(2000) + 1),
				Count:  1,
			})
		}
	})
}
