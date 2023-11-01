package commonResponse

import "fmt"

type CommonResponse struct {
	RetCode int    `json:"retCode"`
	RetMsg  string `json:"retMsg"`
}

type ErrorResponse struct {
	RetCode int
	RetMsg  string
}

func (r *ErrorResponse) Error() string {
	return fmt.Sprintf("%d, %s", r.RetCode, r.RetMsg)
}

func (cr CommonResponse) CheckSuccess() error {
	if cr.RetCode != 0 {
		return &ErrorResponse{
			RetCode: cr.RetCode,
			RetMsg:  cr.RetMsg,
		}
	} else {
		return nil
	}
}
