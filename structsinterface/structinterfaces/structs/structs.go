package structs

type Product struct {
	Id    uint     `json:"id"`
	Name  string   `json:"name"`
	Type  Type     `json:"type"`
	Price float64  `json:"price"`
	Tags  []string `json:"tags"`
	Count int      `json:"count"`
}

type Type struct {
	Id          uint   `json:"id`
	Code        string `json:"code`
	Description string `json:"description`
}

func (p Product) TotalPrice() float64 {

	return p.Price * float64(p.Count)
}

func (p Product) SetName(name string) { // esto en si va a generar una copia de la variable y moriria aca.
	p.Name = name
}

func (p *Product) SetName2(name string) { // esto va a modificar la referencia al objeto receptor, entonces modifica
	p.Name = name
}

func (p *Product) AddTags(tags ...string) {
	p.Tags = append(p.Tags, tags...)

}

type Cart struct {
	Id       uint      `json:"id"`
	UserId   uint      `json:"user_id"`
	Products []Product `json:"products"`
}

func (c *Cart) AddProductToCart(products ...Product) {

	c.Products = append(c.Products, products...)
}

func (c Cart) Total() float64 {
	var total float64
	for _, v := range c.Products {
		total += v.TotalPrice()
	}
	return total
}

func NewCart(userId uint) Cart {
	return Cart{UserId: userId}
}

/*



Cuando usas func (p Product) TotalPrice(...),
 el método recibe una copia de la estructura Product.
Cuando usas func (p *Product) TotalPrice(...),
 el método recibe un puntero a la estructura Product (es decir, la dirección en memoria del original).
En tu caso, como el método TotalPrice no modifica el contenido de Product (solo recorre el slice que le pasas), ambos funcionarán igual. Pero:

Si dentro del método quisieras modificar algún campo de Product (por ejemplo, p.Price = 100), solo el método con receptor puntero (*Product) afectaría al original fuera del método.
El método con receptor por valor (Product) solo modificaría la copia local, no el original.
En resumen:

(p Product): recibe una copia, no puede modificar el original.
(p *Product): recibe un puntero, puede modificar el original.
Para métodos que no modifican el struct, puedes usar cualquiera. Para métodos que sí lo hacen, usa siempre el puntero. Además, usar punteros es más eficiente si el struct es grande, porque no se copia toda la estructura.

*/
