package app

import "github.com/najeen182/gumleaf/internal/compose"

// decision is what was settled for one image in the file: next is empty
// when it stays.
type decision struct {
	svc  compose.Service
	next string
}

func alreadyDecided(decided []decision, svc compose.Service) bool {
	for _, d := range decided {
		if d.svc.SharesImage(svc) {
			return true
		}
	}
	return false
}

// bumpsFor lists every service whose image changed, including those that
// share a bumped image without being managed themselves.
func bumpsFor(services []compose.Service, decided []decision) []Bump {
	var bumps []Bump
	for _, svc := range services {
		for _, d := range decided {
			if d.next != "" && d.svc.SharesImage(svc) {
				bumps = append(bumps, Bump{Service: svc.Name, From: svc.Image, To: d.next})
			}
		}
	}
	return bumps
}
