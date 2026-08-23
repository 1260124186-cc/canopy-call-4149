package storage

import "fmt"

func formatID(n uint64) string { return fmt.Sprintf("obs-%06d", n) }
