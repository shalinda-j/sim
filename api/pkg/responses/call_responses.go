package responses

import "github.com/NdoleStudio/httpsms/pkg/entities"

// CallResponse is the payload containing entities.Call
type CallResponse struct {
	response
	Data entities.Call `json:"data"`
}

// CallsResponse is the payload containing []entities.Call
type CallsResponse struct {
	response
	Data []entities.Call `json:"data"`
}
