package services

import (
	"fmt"
	"sync"
	"testing"

	"go-microservice/models"
)

func TestUserServiceConcurrentAccess(t *testing.T) {
	svc := NewUserService()
	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			created := svc.Create(models.User{
				Name:  fmt.Sprintf("User-%d", n),
				Email: fmt.Sprintf("user%d@example.com", n),
			})
			if created.ID <= 0 {
				t.Errorf("expected positive ID, got %d", created.ID)
			}
			_, _ = svc.GetByID(created.ID)
			_ = svc.GetAll()
		}(i)
	}

	wg.Wait()

	all := svc.GetAll()
	if len(all) != 50 {
		t.Fatalf("expected 50 users, got %d", len(all))
	}
}
