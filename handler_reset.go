package main

import (
	"context"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: %v", cmd.name)
	}

	err := s.db.ResetUser(context.Background())
	if err != nil {
		return err
	}

	return nil
}
