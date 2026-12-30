package application

import "strings"

func(s *ProductService) ConstructImageURL(imageKey string) string {
	return strings.TrimRight(s.cloudFrontURL, "/") + "/" + imageKey
}