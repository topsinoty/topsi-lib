package artifact

import (
	"encoding/binary"
	"math"
	"unicode/utf8"
)

type reader struct {
	contents []byte
	at       int
	broken   bool
}

func (source *reader) done() bool {
	return source.broken || source.at >= len(source.contents)
}

func (source *reader) take(count int) []byte {
	if source.broken || count < 0 || count > len(source.contents)-source.at {
		source.broken = true

		return []byte{}
	}

	taken := source.contents[source.at : source.at+count]
	source.at += count

	return taken
}

func (source *reader) rest() []byte {
	return source.take(len(source.contents) - source.at)
}

func (source *reader) byte() byte {
	taken := source.take(1)

	if len(taken) == 0 {
		return 0
	}

	return taken[0]
}

func (source *reader) size() int {
	value, width := binary.Uvarint(source.contents[min(source.at, len(source.contents)):])

	if source.broken || width <= 0 || width > 5 || value > math.MaxUint32 || value > math.MaxInt {
		source.broken = true

		return 0
	}

	source.at += width

	return int(value)
}

func (source *reader) name() string {
	text := source.take(source.size())

	if !utf8.Valid(text) {
		source.broken = true
	}

	return string(text)
}
