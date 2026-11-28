package info

import (
	"NintendoChannel/common"
	"bytes"
	"encoding/binary"
)

type VideoTable struct {
	ID          uint32
	VideoType   uint8
	Unknown     [14]byte
	RatingID    uint8
	VideoLength uint16
	Unknown2    uint8
	Title       [51]uint16
}

func (i *Info) WriteVideos(buffer *bytes.Buffer, videos []VideoTable) {
	if len(videos) == 0 {
		return
	}
	i.Header.NumberOfVideoTables = uint32(len(videos))
	i.Header.VideoTableOffset = i.GetCurrentSize(buffer)
	err := binary.Write(buffer, binary.BigEndian, videos)
	common.CheckError(err)
}
