package consensus

import (
	"testing"
	"time"
)

func TestRaftNode_Initialization(t *testing.T) {
	node := NewRaftNode("node1", 150*time.Millisecond, 300*time.Millisecond, 50*time.Millisecond)
	
	if node.ID != "node1" {
		t.Errorf("ID = %q, want node1", node.ID)
	}
	if node.State != Follower {
		t.Errorf("Initial state = %v, want Follower", node.State)
	}
	if node.CurrentTerm != 0 {
		t.Errorf("CurrentTerm = %d, want 0", node.CurrentTerm)
	}
}

func TestRaftNode_BecomeCandidate(t *testing.T) {
	node := NewRaftNode("node1", 150*time.Millisecond, 300*time.Millisecond, 50*time.Millisecond)
	
	node.BecomeCandidate()
	
	if node.State != Candidate {
		t.Errorf("State = %v, want Candidate", node.State)
	}
	if node.CurrentTerm != 1 {
		t.Errorf("CurrentTerm = %d, want 1", node.CurrentTerm)
	}
	if node.VotedFor != "node1" {
		t.Errorf("VotedFor = %q, want node1", node.VotedFor)
	}
}

func TestRaftNode_BecomeLeader(t *testing.T) {
	node := NewRaftNode("node1", 150*time.Millisecond, 300*time.Millisecond, 50*time.Millisecond)
	node.BecomeCandidate()
	node.BecomeLeader()
	
	if node.State != Leader {
		t.Errorf("State = %v, want Leader", node.State)
	}
}

func TestRaftNode_ReceiveHeartbeat(t *testing.T) {
	node := NewRaftNode("node1", 150*time.Millisecond, 300*time.Millisecond, 50*time.Millisecond)
	node.BecomeCandidate()
	node.BecomeLeader()
	
	// Simulate receiving heartbeat from higher term leader
	node.ReceiveHeartbeat("node2", 2)
	
	if node.State != Follower {
		t.Errorf("State = %v, want Follower", node.State)
	}
	if node.CurrentTerm != 2 {
		t.Errorf("CurrentTerm = %d, want 2", node.CurrentTerm)
	}
}

func TestRaftNode_RequestVote(t *testing.T) {
	node := NewRaftNode("node1", 150*time.Millisecond, 300*time.Millisecond, 50*time.Millisecond)
	
	// Vote for candidate with higher term
	granted := node.RequestVote("node2", 1, 0, 0)
	if !granted {
		t.Error("Should grant vote for higher term")
	}
	if node.VotedFor != "node2" {
		t.Errorf("VotedFor = %q, want node2", node.VotedFor)
	}
	
	// Should not vote again in same term
	granted = node.RequestVote("node3", 1, 0, 0)
	if granted {
		t.Error("Should not grant second vote in same term")
	}
}
