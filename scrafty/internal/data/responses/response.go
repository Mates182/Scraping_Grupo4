package responses

type Response struct {
	Benford []int `json:"benford"`
	Reales  []int `json:"reales"`
}
