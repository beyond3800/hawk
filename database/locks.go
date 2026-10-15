package database


func (b *Builder) SkipLocked() *Builder {

	b.skipLocked = true
	return b
}