package replication

import (
	"sync"
)

type Replica struct {
	ID      string
	Address string
	Role    string
}

type ReplicationManager struct {
	mu       sync.RWMutex
	leader   *Replica
	followers []*Replica
	maxFollowers int
}

func NewReplicationManager(maxFollowers int) *ReplicationManager {
	return &ReplicationManager{maxFollowers: maxFollowers}
}

func (rm *ReplicationManager) SetLeader(r *Replica) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	r.Role = "leader"
	rm.leader = r
}

func (rm *ReplicationManager) AddFollower(r *Replica) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if len(rm.followers) >= rm.maxFollowers {
		return ErrMaxFollowersReached
	}
	r.Role = "follower"
	rm.followers = append(rm.followers, r)
	return nil
}

func (rm *ReplicationManager) Followers() []*Replica {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	result := make([]*Replica, len(rm.followers))
	copy(result, rm.followers)
	return result
}
