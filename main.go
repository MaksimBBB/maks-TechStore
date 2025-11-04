package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Product struct {
	ID          int
	Name        string
	Description string
	Price       float64
	Category    string
	Stock       int
	IsActive    bool
}

type Customer struct {
	ID       int
	Name     string
	Email    string
	Phone    string
	Address  string
	JoinedAt time.Time
}

type CartItem struct {
	ProductID int
	Name      string
	Price     float64
	Quantity  int
}

type Cart struct {
	CustomerID int
	Items      []CartItem
	Discount   float64
}

type OrderStatus string

const ( // Можливі статуси замовлення
	Pending    OrderStatus = "pending"
	Processing OrderStatus = "processing"
	Shipped    OrderStatus = "shipped"
	Delivered  OrderStatus = "delivered"
	Cancelled  OrderStatus = "cancelled"
)

type Order struct {
	ID         int
	CustomerID int
	Items      []CartItem
	Subtotal   float64
	Discount   float64
	Shipping   float64
	Total      float64
	Status     OrderStatus
	CreatedAt  time.Time
}

type Store struct {
	Name      string
	Products  []Product
	Customers []Customer
	Orders    []Order
	Carts     map[int]Cart

	nextProductID  int
	nextCustomerID int
	nextOrderID    int
}

func initializeStore() *Store {
	return &Store{
		Name:           "TechStore",
		Products:       make([]Product, 0),
		Customers:      make([]Customer, 0),
		Orders:         make([]Order, 0),
		Carts:          make(map[int]Cart),
		nextProductID:  1,
		nextCustomerID: 1,
		nextOrderID:    1,
	}
}

func (s *Store) AddProduct(p Product) {
	p.ID = s.nextProductID
	s.nextProductID++
	s.Products = append(s.Products, p)
}

func (s *Store) FindProductByID(id int) *Product {
	for i := range s.Products {
		if s.Products[i].ID == id {
			return &s.Products[i]
		}
	}
	return nil
}

func (s *Store) RemoveProductByID(id int) bool {
	for i := range s.Products {
		if s.Products[i].ID == id {
			s.Products = append(s.Products[:i], s.Products[i+1:]...)
			return true
		}
	}
	return false
}

func (s *Store) SearchProductsByName(name string) []Product {
	res := make([]Product, 0)
	q := strings.ToLower(name)
	for _, p := range s.Products {
		if strings.Contains(strings.ToLower(p.Name), q) {
			res = append(res, p)
		}
	}
	return res
}

func (s *Store) SearchProductsByCategory(cat string) []Product {
	res := make([]Product, 0)
	q := strings.ToLower(cat)
	for _, p := range s.Products {
		if strings.ToLower(p.Category) == q {
			res = append(res, p)
		}
	}
	return res
}

func (s *Store) UpdateProduct(id int, price float64, stock int) bool {
	p := s.FindProductByID(id)
	if p == nil {
		return false
	}
	p.Price = price
	p.Stock = stock
	return true
}

func (s *Store) AddCustomer(c Customer) {
	c.ID = s.nextCustomerID
	s.nextCustomerID++
	c.JoinedAt = time.Now()
	s.Customers = append(s.Customers, c)
}

func (s *Store) FindCustomerByID(id int) *Customer {
	for i := range s.Customers {
		if s.Customers[i].ID == id {
			return &s.Customers[i]
		}
	}
	return nil
}

func (s *Store) UpdateCustomer(id int, name, email, phone, address string) bool {
	c := s.FindCustomerByID(id)
	if c == nil {
		return false
	}
	if name != "" {
		c.Name = name
	}
	if email != "" {
		c.Email = email
	}
	if phone != "" {
		c.Phone = phone
	}
	if address != "" {
		c.Address = address
	}
	return true
}

func (s *Store) GetOrCreateCart(customerID int) Cart {
	cart, ok := s.Carts[customerID]
	if !ok {
		cart = Cart{CustomerID: customerID, Items: make([]CartItem, 0), Discount: 0}
		s.Carts[customerID] = cart
	}
	return cart
}

func (s *Store) SaveCart(cart Cart) {
	s.Carts[cart.CustomerID] = cart
}

func (s *Store) AddToCart(customerID, productID, quantity int) (string, bool) {
	p := s.FindProductByID(productID)
	if p == nil || !p.IsActive {
		return "Товар не знайдено або неактивний.", false
	}
	if quantity <= 0 {
		return "Кількість має бути > 0.", false
	}
	if p.Stock < quantity {
		return "Недостатньо товару на складі.", false
	}
	cart := s.GetOrCreateCart(customerID)
	found := false
	for i := range cart.Items {
		if cart.Items[i].ProductID == productID {
			cart.Items[i].Quantity += quantity
			found = true
			break
		}
	}
	if !found {
		cart.Items = append(cart.Items, CartItem{ProductID: p.ID, Name: p.Name, Price: p.Price, Quantity: quantity})
	}
	s.SaveCart(cart)
	return fmt.Sprintf("Товар \"%s\" (%d шт.) додано до кошика!", p.Name, quantity), true
}

func (s *Store) RemoveFromCart(customerID, productID int) (string, bool) {
	cart := s.GetOrCreateCart(customerID)
	for i := range cart.Items {
		if cart.Items[i].ProductID == productID {
			cart.Items = append(cart.Items[:i], cart.Items[i+1:]...)
			s.SaveCart(cart)
			return "Товар видалено з кошика.", true
		}
	}
	return "Товар не знайдено в кошику.", false
}

func (s *Store) ViewCart(customerID int) (Cart, bool) {
	cart, ok := s.Carts[customerID]
	return cart, ok
}

func (cart *Cart) Subtotal() float64 {
	total := 0.0
	for _, it := range cart.Items {
		total += it.Price * float64(it.Quantity)
	}
	return total
}

func (s *Store) ApplyDiscountToCart(customerID int, discount float64) (string, bool) {
	if discount < 0 || discount > 100 {
		return "Невірний відсоток знижки.", false
	}
	cart := s.GetOrCreateCart(customerID)
	cart.Discount = discount
	s.SaveCart(cart)
	return fmt.Sprintf("Знижка %.2f%% застосована до кошика.", discount), true
}

func (s *Store) CreateOrderFromCart(customerID int, shipping float64) (Order, string, bool) {
	cart, ok := s.Carts[customerID]
	if !ok || len(cart.Items) == 0 {
		return Order{}, "Кошик порожній.", false
	}
	for _, it := range cart.Items {
		p := s.FindProductByID(it.ProductID)
		if p == nil || p.Stock < it.Quantity {
			return Order{}, fmt.Sprintf("Недостатньо товару на складі для %s.", it.Name), false
		}
	}
	for _, it := range cart.Items {
		p := s.FindProductByID(it.ProductID)
		p.Stock -= it.Quantity
	}

	sub := cart.Subtotal()
	d := cart.Discount
	discountAmount := sub * d / 100.0
	total := sub - discountAmount + shipping

	order := Order{
		ID:         s.nextOrderID,
		CustomerID: customerID,
		Items:      cart.Items,
		Subtotal:   sub,
		Discount:   d,
		Shipping:   shipping,
		Total:      total,
		Status:     Pending,
		CreatedAt:  time.Now(),
	}
	s.nextOrderID++
	s.Orders = append(s.Orders, order)
	cart.Items = make([]CartItem, 0)
	cart.Discount = 0
	s.SaveCart(cart)
	return order, fmt.Sprintf("Замовлення #%d успішно створено!", order.ID), true
}

func (s *Store) GetOrdersByCustomer(customerID int) []Order {
	res := make([]Order, 0)
	for _, o := range s.Orders {
		if o.CustomerID == customerID {
			res = append(res, o)
		}
	}
	return res
}

func (s *Store) ChangeOrderStatus(orderID int, status OrderStatus) bool {
	for i := range s.Orders {
		if s.Orders[i].ID == orderID {
			s.Orders[i].Status = status
			return true
		}
	}
	return false
}

var reader = bufio.NewReader(os.Stdin)

func readLine(prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func readInt(prompt string) int {
	for {
		s := readLine(prompt)
		n, err := strconv.Atoi(s)
		if err == nil {
			return n
		}
		fmt.Println("Будь ласка, введіть ціле число.")
	}
}

func readFloat(prompt string) float64 {
	for {
		s := readLine(prompt)
		f, err := strconv.ParseFloat(s, 64)
		if err == nil {
			return f
		}
		fmt.Println("Будь ласка, введіть число (може мати дробову частину).")
	}
}

func mainMenu(s *Store) {
	for {
		fmt.Println()
		fmt.Println("=== Онлайн-магазин \"TechStore\" ===")
		fmt.Println()
		fmt.Println("Головне меню:")
		fmt.Println("1. Управління товарами")
		fmt.Println("2. Управління клієнтами")
		fmt.Println("3. Кошик покупок")
		fmt.Println("4. Замовлення")
		fmt.Println("5. Статистика магазину")
		fmt.Println("6. Вихід")
		choice := readLine("> ")
		switch choice {
		case "1":
			productsMenu(s)
		case "2":
			customersMenu(s)
		case "3":
			cartMenu(s)
		case "4":
			ordersMenu(s)
		case "5":
			printStats(s)
		case "6":
			fmt.Println("До побачення!")
			return
		default:
			fmt.Println("Невірний вибір, спробуйте ще раз.")
		}
	}
}

func productsMenu(s *Store) {
	for {
		fmt.Println()
		fmt.Println("--- Меню товарів ---")
		fmt.Println("1. Додати товар")
		fmt.Println("2. Переглянути всі товари")
		fmt.Println("3. Знайти товар за ID")
		fmt.Println("4. Пошук за категорією")
		fmt.Println("5. Оновити товар")
		fmt.Println("6. Видалити товар")
		fmt.Println("7. Повернутися до головного меню")
		choice := readLine("> ")
		switch choice {
		case "1":
			addProductInteractive(s)
		case "2":
			listAllProducts(s)
		case "3":
			id := readInt("Введіть ID товару: ")
			p := s.FindProductByID(id)
			if p == nil {
				fmt.Println("Товар не знайдено.")
			} else {
				printProduct(*p)
			}
		case "4":
			cat := readLine("Введіть категорію: ")
			res := s.SearchProductsByCategory(cat)
			if len(res) == 0 {
				fmt.Println("Товарів у цій категорії не знайдено.")
			} else {
				for _, p := range res {
					printProduct(p)
				}
			}
		case "5":
			id := readInt("Введіть ID товару для оновлення: ")
			price := readFloat("Введіть нову ціну: ")
			stock := readInt("Введіть нову кількість на складі: ")
			if s.UpdateProduct(id, price, stock) {
				fmt.Println("Товар успішно оновлено.")
			} else {
				fmt.Println("Не вдалося оновити товар (перевірте ID).")
			}
		case "6":
			id := readInt("Введіть ID товару для видалення: ")
			if s.RemoveProductByID(id) {
				fmt.Println("Товар видалено з каталогу.")
			} else {
				fmt.Println("Не знайдено товар з таким ID.")
			}
		case "7":
			return
		default:
			fmt.Println("Невірний вибір")
		}
	}
}

func addProductInteractive(s *Store) {
	fmt.Println()
	fmt.Println("--- Додавання товару ---")
	name := readLine("Введіть назву товару: ")
	desc := readLine("Введіть опис: ")
	price := readFloat("Введіть ціну: ")
	category := readLine("Введіть категорію: ")
	stock := readInt("Введіть кількість на складі: ")
	p := Product{
		Name:        name,
		Description: desc,
		Price:       price,
		Category:    category,
		Stock:       stock,
		IsActive:    true,
	}
	s.AddProduct(p)
	fmt.Printf("\nТовар \"%s\" успішно додано до каталогу!\n", name)
}

func listAllProducts(s *Store) {
	fmt.Println()
	fmt.Println("--- Всі товари ---")
	if len(s.Products) == 0 {
		fmt.Println("Каталог порожній.")
		return
	}
	for _, p := range s.Products {
		printProduct(p)
	}
}

func printProduct(p Product) {
	status := "Неактивний"
	if p.IsActive {
		status = "Активний"
	}
	fmt.Printf("ID: %d | %s | Категорія: %s | Ціна: %.2f грн | Наявність: %d шт. | %s\n", p.ID, p.Name, p.Category, p.Price, p.Stock, status)
}

func customersMenu(s *Store) {
	for {
		fmt.Println()
		fmt.Println("--- Управління клієнтами ---")
		fmt.Println("1. Реєстрація нового клієнта")
		fmt.Println("2. Перегляд інформації про клієнта")
		fmt.Println("3. Оновити контактні дані клієнта")
		fmt.Println("4. Повернутися до головного меню")
		choice := readLine("> ")
		switch choice {
		case "1":
			name := readLine("Введіть ім'я клієнта: ")
			email := readLine("Введіть email: ")
			phone := readLine("Введіть телефон: ")
			addr := readLine("Введіть адресу: ")
			c := Customer{Name: name, Email: email, Phone: phone, Address: addr}
			s.AddCustomer(c)
			fmt.Printf("Клієнт %s зареєстрований з ID %d\n", name, c.ID)
		case "2":
			id := readInt("Введіть ID клієнта: ")
			c := s.FindCustomerByID(id)
			if c == nil {
				fmt.Println("Клієнта не знайдено.")
			} else {
				printCustomer(*c)
			}
		case "3":
			id := readInt("Введіть ID клієнта для оновлення: ")
			name := readLine("Нове ім'я (залиште порожнім щоб не змінювати): ")
			email := readLine("Новий email (залиште порожнім щоб не змінювати): ")
			phone := readLine("Новий телефон (залиште порожнім щоб не змінювати): ")
			addr := readLine("Нова адреса (залиште порожнім щоб не змінювати): ")
			if s.UpdateCustomer(id, name, email, phone, addr) {
				fmt.Println("Дані клієнта оновлено.")
			} else {
				fmt.Println("Не вдалося оновити (перевірте ID).")
			}
		case "4":
			return
		default:
			fmt.Println("Невірний вибір")
		}
	}
}

func printCustomer(c Customer) {
	fmt.Printf("ID: %d | %s | Email: %s | Телефон: %s | Адреса: %s | Зареєстрований: %s\n", c.ID, c.Name, c.Email, c.Phone, c.Address)
}

func cartMenu(s *Store) {
	fmt.Println()
	id := readInt("Введіть ID клієнта: ")
	if s.FindCustomerByID(id) == nil {
		fmt.Println("Клієнта з таким ID не існує.")
		return
	}
	for {
		fmt.Println()
		fmt.Println("--- Меню кошика ---")
		fmt.Println("1. Додати товар до кошика")
		fmt.Println("2. Видалити товар з кошика")
		fmt.Println("3. Переглянути кошик")
		fmt.Println("4. Застосувати знижку")
		fmt.Println("5. Оформити замовлення")
		fmt.Println("6. Повернутися до головного меню")
		choice := readLine("> ")
		switch choice {
		case "1":
			productID := readInt("Введіть ID товару: ")
			quantity := readInt("Введіть кількість: ")
			fmt.Println(id, productID, quantity)
		case "2":
			pid := readInt("Введіть ID товару для видалення: ")
			msg, _ := s.RemoveFromCart(id, pid)
			fmt.Println(msg)
		case "3":
			cart, _ := s.ViewCart(id)
			printCart(s, cart)
		case "4":
			d := readFloat("Введіть відсоток знижки (0-100): ")
			msg, ok := s.ApplyDiscountToCart(id, d)
			fmt.Println(msg)
			if ok {
			}
		case "5":
			cart, ok := s.ViewCart(id)
			if !ok || len(cart.Items) == 0 {
				fmt.Println("Кошик порожній.")
				continue
			}
			shipping := readFloat("Введіть вартість доставки: ")
			fmt.Printf("Загальна сума до сплати (без підтвердження): %.2f грн\n", cart.Subtotal()-cart.Subtotal()*cart.Discount/100+shipping)
			conf := readLine("Підтвердити замовлення? (y/n): ")
			if strings.ToLower(conf) == "y" {
				order, msg, ok := s.CreateOrderFromCart(id, shipping)
				if ok {
					fmt.Println(msg)
					fmt.Printf("Статус: %s\n", order.Status)
				} else {
					fmt.Println(msg)
				}
			}
		case "6":
			return
		default:
			fmt.Println("Невірний вибір")
		}
	}
}

func printCart(s *Store, cart Cart) {
	if len(cart.Items) == 0 {
		fmt.Println("Кошик порожній.")
		return
	}
	cust := s.FindCustomerByID(cart.CustomerID)
	name := "(Невідомий клієнт)"
	if cust != nil {
		name = cust.Name
	}
	fmt.Println()
	fmt.Printf("--- Ваш кошик ---\nКлієнт: %s\n", name)
	for i, it := range cart.Items {
		fmt.Printf("%d. %s x%d - %.2f грн\n", i+1, it.Name, it.Quantity, it.Price*float64(it.Quantity))
	}
	fmt.Printf("Знижка: %.2f%%\n", cart.Discount)
	total := cart.Subtotal() - cart.Subtotal()*cart.Discount/100.0
	fmt.Printf("Загальна сума: %.2f грн\n", total)
}

func ordersMenu(s *Store) {
	for {
		fmt.Println()
		fmt.Println("--- Меню замовлень ---")
		fmt.Println("1. Переглянути історію замовлень клієнта")
		fmt.Println("2. Змінити статус замовлення")
		fmt.Println("3. Переглянути всі замовлення")
		fmt.Println("4. Повернутися до головного меню")
		choice := readLine("> ")
		switch choice {
		case "1":
			id := readInt("Введіть ID клієнта: ")
			orders := s.GetOrdersByCustomer(id)
			if len(orders) == 0 {
				fmt.Println("Замовлень не знайдено.")
			} else {
				for _, o := range orders {
					printOrder(o)
				}
			}
		case "2":
			oid := readInt("Введіть ID замовлення: ")
			fmt.Println("Доступні статуси: pending, processing, shipped, delivered, cancelled")
			st := readLine("Введіть новий статус: ")
			ok := s.ChangeOrderStatus(oid, OrderStatus(st))
			if ok {
				fmt.Println("Статус замовлення змінено.")
			} else {
				fmt.Println("Не знайдено замовлення з таким ID.")
			}
		case "3":
			if len(s.Orders) == 0 {
				fmt.Println("Замовлень немає.")
			} else {
				for _, o := range s.Orders {
					printOrder(o)
				}
			}
		case "4":
			return
		default:
			fmt.Println("Невірний вибір")
		}
	}
}

func printOrder(o Order) {
	fmt.Println()
	fmt.Printf("Замовлення #%d | Клієнт ID: %d | Статус: %s | Створено: %s\n", o.ID, o.CustomerID, o.Status, o.CreatedAt.Format("2006-01-02 15:04"))
	for _, it := range o.Items {
		fmt.Printf("- %s x%d - %.2f грн\n", it.Name, it.Quantity, it.Price*float64(it.Quantity))
	}
	fmt.Printf("Підсумок: %.2f грн | Знижка: %.2f%% | Доставка: %.2f грн | Всього: %.2f грн\n", o.Subtotal, o.Discount, o.Shipping, o.Total)
}

func printStats(s *Store) {
	fmt.Println()
	fmt.Println("--- Статистика магазину ---")
	fmt.Printf("Кількість товарів в каталозі: %d\n", len(s.Products))
	active := 0
	for _, p := range s.Products {
		if p.IsActive {
			active++
		}
	}
	fmt.Printf("Активних товарів: %d\n", active)
	fmt.Printf("Кількість зареєстрованих клієнтів: %d\n", len(s.Customers))
	fmt.Printf("Кількість замовлень: %d\n", len(s.Orders))
}

func data(s *Store) {
	product := Product{
		Name:        "Ноутбук ASUS",
		Description: "Ігровий ноутбук 15.6 Intel i7",
		Price:       25000.50,
		Category:    "Електроніка",
		Stock:       10,
		IsActive:    true,
	}
	s.AddProduct(product)

	cust := Customer{Name: "Іван Петренко", Email: "ivan@example.com", Phone: "+380501112222", Address: "Харків"}
	s.AddCustomer(cust)
}

func main() {
	store := initializeStore()
	data(store)
	mainMenu(store)
}
