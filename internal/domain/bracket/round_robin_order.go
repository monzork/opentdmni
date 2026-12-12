package bracket

// roundRobinPair is one round-robin pairing: seeds I and J (0-indexed, I<J)
// meeting in Round (1-indexed).
type roundRobinPair struct {
	I, J, Round int
}

// roundRobinOrder returns every pair of n (0-indexed) seeds exactly once, in
// the standard ITTF/circle-method round order: seed 1 stays fixed while the
// rest rotate around it, so it meets the last seed first and works inward,
// meeting seed 2 (the other top seed) only in the final round. An odd n gets
// a bye seed that rotates like any other and whose pairings are dropped, so
// it never shifts which round is "last".
func roundRobinOrder(n int) []roundRobinPair {
	if n < 2 {
		return nil
	}
	m := n
	hasBye := n%2 != 0
	if hasBye {
		m++
	}
	bye := m - 1

	players := make([]int, m)
	for i := range players {
		players[i] = i
	}

	var pairs []roundRobinPair
	for round := 1; round <= m-1; round++ {
		for i := 0; i < m/2; i++ {
			a, b := players[i], players[m-1-i]
			if hasBye && (a == bye || b == bye) {
				continue
			}
			if a > b {
				a, b = b, a
			}
			pairs = append(pairs, roundRobinPair{I: a, J: b, Round: round})
		}
		// Rotate: player 0 stays put, the last player moves to position 1,
		// and everyone else shifts right by one.
		last := players[m-1]
		copy(players[2:], players[1:m-1])
		players[1] = last
	}
	return pairs
}
