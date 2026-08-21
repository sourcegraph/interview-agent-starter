package server

import "example.com/sample/auth"

func Handle(headers map[string]string) int {
	if err := auth.Authenticate(headers); err != nil {
		return 401
	}
	return 200
}
