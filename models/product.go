package models

type Product struct {
	Id int `json:"id"`
	Name string `json:"name"`
	Price int `json:"price"`
	Description string `json:"description"`
	Image string `json:"image"`
}


func (p *Product) IsEmpty() bool{
	return p.Name == "" && p.Description == "" && p.Price == 0
}