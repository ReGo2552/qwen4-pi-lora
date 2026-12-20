package quiltseam

import "context"

// InstallProof stages marks privately until the proof reader reaches EOF.
func (m *Mount) InstallProof(ctx context.Context, base uint64, in <-chan Mark) (uint64, bool, error) {
	rows := []Mark{}
	for {
		if err := ctx.Err(); err != nil {
			return m.Sheet().Revision, false, err
		}
		select {
		case <-ctx.Done():
			return m.Sheet().Revision, false, ctx.Err()
		case row, ok := <-in:
			if !ok {
				rev, won := m.ComparePatch(base, rows...)
				return rev, won, nil
			}
			m.Patch(row)
			rows = append(rows, row)
		}
	}
}
