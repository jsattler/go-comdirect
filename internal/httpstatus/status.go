package httpstatus

import "net/http"

func Is2xx(response *http.Response) bool {
	return response != nil && response.StatusCode >= 200 && response.StatusCode < 300
}
