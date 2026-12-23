package metainfo

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"

	"github.com/anacrolix/torrent/bencode"
	mi "github.com/anacrolix/torrent/metainfo"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
)

func ParseMetaInfoBytes(infoHash protocol.ID, metaInfoBytes []byte) (Info, error) {
	if protocol.ID(mi.HashBytes(metaInfoBytes)) != infoHash {
		return Info{}, errors.New("info bytes have wrong hash")
	}

	if err := checkNesting(metaInfoBytes); err != nil {
		return Info{}, err
	}

	var info Info
	if unmarshalErr := bencode.Unmarshal(metaInfoBytes, &info); unmarshalErr != nil {
		return Info{}, fmt.Errorf("error unmarshaling info bytes: %w", unmarshalErr)
	}

	if info.HasV2() {
		if err := validateV2(info); err != nil {
			return Info{}, err
		}
	}

	return info, nil
}

// maxNesting is far deeper than the directories of any real torrent.
const maxNesting = 128

// checkNesting has to run before decoding: the decoder recurses once per nesting level, and a stack overflow ends
// the process without a chance to recover.
func checkNesting(b []byte) error {
	depth := 0

	for i := 0; i < len(b); i++ {
		switch b[i] {
		case 'd', 'l':
			depth++
			if depth > maxNesting {
				return errors.New("info bytes are nested too deeply")
			}
		case 'e':
			depth--
		case 'i':
			n := bytes.IndexByte(b[i:], 'e')
			if n < 0 {
				return errors.New("unterminated integer in info bytes")
			}

			i += n
		default:
			n := max(bytes.IndexByte(b[i:], ':'), 0)

			length, err := strconv.ParseUint(string(b[i:i+n]), 10, 31)
			if err != nil || length >= uint64(len(b)-i-n) {
				return errors.New("invalid string length in info bytes")
			}

			i += n + int(length)
		}
	}

	return nil
}

// validateV2 rejects values that make the methods of Info panic.
func validateV2(info Info) (err error) {
	if info.PieceLength <= 0 {
		return errors.New("invalid piece length")
	}

	info.FileTree.Walk(nil, func(_ []string, ft *mi.FileTree) {
		if n := len(ft.File.PiecesRoot); n != 0 && n < 32 {
			err = errors.New("invalid pieces root")
		}
	})

	return err
}
