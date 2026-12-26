// Hello SObai k ajke amra GoRuntime, Go Routine, GO Shedular er details janbo.. 

package main
import "fmt"

type Product struct {
	Name  string
	Price int
	Email string
	Phone string
}

func SaveOrderToDB( name string, price int){
	fmt.Println("Save to Successfully at Db. Name: ", name," Price: ", price)
}

func CreateInvoice(name string, price int) int{
	fmt.Println("Successfully created Invoice of Product Name: ",name ,"and price amount ",price)
	Invoiceid:= price
	return Invoiceid
}	
func SentInvoiceAtEmail(invoiceID int, email string) {
	fmt.Println("Fetching Invoice using invoice id.... found")
	fmt.Println("Email sent ......")
}

func SMSSent(phone string, id int) {
	fmt.Println("Fetching Invoice using invoice id.... found")
	fmt.Println("SMS sent ......")
}

func OrderConfirmations(p Product) {
	SaveOrderToDB(p.Name, p.Price)
	invoiceID := CreateInvoice(p.Name, p.Price)
	SentInvoiceAtEmail(invoiceID, p.Email)
	SMSSent(p.Phone, invoiceID)
}

func main(){
	data:= Product{
		Name: "Laptop",
		Phone: "+88013171748",
		Email: "raihanuldev@gmail.com",
		Price: 321,
	}
	OrderConfirmations(data)
}
