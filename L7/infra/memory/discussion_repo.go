package memory

import (
	"sync"

	"L7/domain"
	"L7/domain/discussion"
)

type DiscussionRepo struct {
	mu    sync.RWMutex
	items map[domain.EventID]*discussion.Discussion
}

func NewDiscussionRepo() *DiscussionRepo {
	return &DiscussionRepo{
		items: make(map[domain.EventID]*discussion.Discussion),
	}
}

func (r *DiscussionRepo) Save(disc *discussion.Discussion) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[disc.EventID()] = disc
	return nil
}

func (r *DiscussionRepo) FindByEvent(eventID domain.EventID) (*discussion.Discussion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	disc, ok := r.items[eventID]
	if !ok {
		return nil, nil
	}
	return disc, nil
}
