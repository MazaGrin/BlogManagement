package services

import (
	"BlogManagement/internal/model"
	"BlogManagement/internal/storage"
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

type PostService struct {
	postRepo storage.PostRepository
}

func NewPostService(postRepo storage.PostRepository) *PostService {
	return &PostService{postRepo: postRepo}
}

func (s *PostService) Create(post model.Post) (*model.Post, error) {
	if post.State == "" {
		if post.PublishAt.After(time.Now()) {
			post.State = "DRAFT"
		} else {
			post.State = "PUBLISHED"
		}
	}

	createdPost, err := s.postRepo.Create(post)
	if err != nil {
		return nil, err
	}

	return createdPost, nil
}

func (s *PostService) GetById(id uint) (*model.Post, error) {
	post, err := s.postRepo.GetById(id)
	if err != nil {
		return nil, err // возвращаем nil и ошибку
	}
	return post, nil

}

func (s *PostService) Update(post model.Post) error {
	return s.postRepo.Update(post)
}

func (s *PostService) Delete(id uint) error {
	return s.postRepo.Delete(id)
}

func (s *PostService) List() ([]model.Post, error) {
	return s.postRepo.List()
}
func (s *PostService) GetAll(limit, offset int) ([]model.Post, error) {
	return s.postRepo.GetAll(limit, offset)
}

// GetWithPagination возвращает посты с полной информацией о пагинации
func (s *PostService) GetWithPagination(page, pageSize int) ([]model.Post, error) {

	posts, err := s.postRepo.GetAll(page, pageSize)
	if err != nil {
		return nil, err
	}

	return posts, nil
}

func (s *PostService) GetPostsToPublish() ([]model.Post, error) {
	return s.postRepo.GetPostsToPublish()
}

func (s *PostService) PublishPost(postId uint) error {
	post, err := s.postRepo.GetById(postId)
	if err != nil {
		return err
	}
	if post == nil {
		return fmt.Errorf("post not found")
	}
	post.State = "PUBLISHED"
	post.UpdatedAt = time.Now()
	return s.postRepo.Update(*post)
}

func (s *PostService) StartPublicationScheduler(ctx context.Context, wg *sync.WaitGroup) {
	const numWorkers = 5
	const checkInterval = 30 * time.Second

	jobs := make(chan uint, 100)

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			log.Printf("Worker %d: Started", workerID)
			for {
				select {
				case postID, ok := <-jobs:
					if !ok {
						log.Printf("Worker %d: Jobs channel closed, stopping", workerID)
						return
					}
					log.Printf("Worker %d: Publishing post %d", workerID, postID)
					if err := s.PublishPost(postID); err != nil {
						log.Printf("Worker %d: Failed to publish post %d: %v", workerID, postID, err)
					} else {
						log.Printf("Worker %d: Successfully published post %d", workerID, postID)
					}
				case <-ctx.Done():
					log.Printf("Worker %d: Context cancelled, stopping", workerID)
					return
				}
			}
		}(i)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(checkInterval)
		defer ticker.Stop()

		log.Println("Scheduler: Running initial check for posts to publish")
		if posts, err := s.GetPostsToPublish(); err == nil {
			log.Printf("Scheduler: Found %d posts to publish in initial check", len(posts))
			for _, post := range posts {
				select {
				case jobs <- post.Id:
					log.Printf("Scheduler: Queued post %d for publishing", post.Id)
				case <-ctx.Done():
					close(jobs)
					return
				}
			}
		} else {
			log.Printf("Scheduler: Failed to get posts to publish in initial check: %v", err)
		}

		for {
			select {
			case <-ticker.C:
				log.Println("Scheduler: Checking for posts to publish")
				posts, err := s.GetPostsToPublish()
				if err != nil {
					log.Printf("Scheduler: Failed to get posts to publish: %v", err)
					continue
				}
				log.Printf("Scheduler: Found %d posts to publish", len(posts))
				for _, post := range posts {
					select {
					case jobs <- post.Id:
						log.Printf("Scheduler: Queued post %d for publishing", post.Id)
					case <-ctx.Done():
						close(jobs)
						return
					}
				}
			case <-ctx.Done():
				log.Println("Scheduler: Stopping")
				close(jobs)
				return
			}
		}
	}()
}
