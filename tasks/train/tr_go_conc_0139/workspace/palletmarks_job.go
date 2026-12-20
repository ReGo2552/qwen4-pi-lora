package palletmarks

type Job struct{ Pallet, Layer, Mask int }

func cells(mask int) uint8 { return uint8(mask & 127) }
