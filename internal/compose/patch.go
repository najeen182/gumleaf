package compose

import (
	"bytes"
	"fmt"

	"github.com/najeen182/gumleaf/internal/domain"
	"go.yaml.in/yaml/v3"
)

// SetImage returns a copy of data where svc's image is replaced by image.
// Only that value changes, so comments and formatting survive and the Git
// diff stays a single line. data must be the bytes svc was parsed from.
func SetImage(data []byte, svc Service, image string) ([]byte, error) {
	if !domain.ValidImage(image) {
		return nil, fmt.Errorf("refusing to write invalid image reference %q", image)
	}
	if svc.at == nil {
		return nil, fmt.Errorf("service %s was not parsed from a compose file", svc.Name)
	}

	start, ok := offset(data, svc.at.Line, svc.at.Column)
	oldToken := []byte(quote(svc.Image, svc.at.Style))
	if !ok || !bytes.HasPrefix(data[start:], oldToken) {
		return nil, fmt.Errorf("service %s: image on line %d does not match parsed value", svc.Name, svc.at.Line)
	}

	newToken := quote(image, svc.at.Style)
	out := make([]byte, 0, len(data)-len(oldToken)+len(newToken))
	out = append(out, data[:start]...)
	out = append(out, newToken...)
	return append(out, data[start+len(oldToken):]...), nil
}

// offset converts a 1-based line and column into a byte offset.
func offset(data []byte, line, column int) (int, bool) {
	pos := 0
	for l := 1; l < line; l++ {
		i := bytes.IndexByte(data[pos:], '\n')
		if i < 0 {
			return 0, false
		}
		pos += i + 1
	}
	pos += column - 1
	return pos, pos >= 0 && pos <= len(data)
}

// quote renders value the way it was written in the file.
func quote(value string, style yaml.Style) string {
	switch style {
	case yaml.DoubleQuotedStyle:
		return `"` + value + `"`
	case yaml.SingleQuotedStyle:
		return "'" + value + "'"
	default:
		return value
	}
}
