package main

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
)

func wireEpisodeXML(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertEpisodeXML(src io.Reader, dst io.Writer) error {

	buf, err := io.ReadAll(src)
	if err != nil {
		return err
	}
	type ep struct {
		Title string `xml:"title,attr"`
	}
	type show struct {
		XMLName  xml.Name `xml:"show"`
		Episodes []ep     `xml:"episode"`
	}
	var schedule show
	for _, line := range strings.Split(string(buf), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && len(schedule.Episodes) == 0 {
			schedule.Episodes = append(schedule.Episodes, ep{line})
		}
	}
	enc := xml.NewEncoder(dst)
	if err := enc.Encode(schedule); err != nil {
		return err
	}
	return enc.Flush()
}
func EpisodeXML(input string) (string, error) {

	raw, err := wireEpisodeXML(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertEpisodeXML(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
