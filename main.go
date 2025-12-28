package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sync"

	"github.com/Albaihaqi354/Weekly-8-golang/fetch"
)

type User struct {
	Name string `json:"name"`
}

func main() {
	// No 1
	// scanner := bufio.NewScanner(os.Stdin)
	// var numbers []int

	// for {
	// 	fmt.Println("Perkalian 2 | Ketik x untuk keluar")
	// 	fmt.Printf("Masukan Angka: ")
	// 	scanner.Scan()
	// 	input := scanner.Text()

	// 	if input == "x" {
	// 		break
	// 	}

	// 	num, err := strconv.Atoi(input)
	// 	if err != nil {
	// 		fmt.Println("Input Harus Angka")
	// 		continue
	// 	}
	// 	numbers = append(numbers, num)
	// }
	// process.ProcessNumber(numbers)

	// No 2
	// urls := []string{
	// 	"https://github.com/Albaihaqi354/",
	// 	"https://www.linkedin.com/in/muhamma-bian-al-baihaqi",
	// 	"https://www.instagram.com/bian.disini/",
	// 	"https://open.spotify.com/user/31nfkewdz7nwtrsdpzjmeicjjb7e?si=7ce8356ac0304dd5",
	// 	"https://pkg.go.dev/time",
	// }

	res, err := http.Get("https://jsonplaceholder.typicode.com/users")
	if err != nil {
		log.Fatal(err)
	}

	respbody, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		log.Fatal(err)
	}

	var users []User
	err = json.Unmarshal(respbody, &users)
	if err != nil {
		log.Fatal(err)
	}

	// for _, user := range users {
	// 	fmt.Printf("Name: %s\n", user.Name)
	// }
	// fmt.Printf("%s", body)

	ch := make(chan string)
	var wg sync.WaitGroup

	for _, url := range users {
		wg.Add(1)
		go fetch.WebFetcher(url.Name, ch, &wg)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	for res := range ch {
		log.Println(res)
	}

	// No 3
	// um := usermanagement.NewUserManager()

	// err := um.AddUser(&usermanagement.User{Id: 1, Name: "Bian"})
	// if err != nil {
	// 	fmt.Println(err)
	// } else {
	// 	fmt.Println("User ditambahkan")
	// }

	// err = um.AddUser(&usermanagement.User{Id: 2, Name: "Koda"})
	// if err != nil {
	// 	fmt.Println(err)
	// } else {
	// 	fmt.Println("User Di tambahkan")
	// }

	// err = um.AddUser(&usermanagement.User{Id: 3, Name: "Dako"})
	// if err != nil {
	// 	fmt.Println(err)
	// } else {
	// 	fmt.Println("User Ditambahkan")
	// }

	// fmt.Println(um.AddUser(&usermanagement.User{Id: 1, Name: "Albaihaqi"}))

	// user, err := um.GetUser(2)
	// if err != nil {
	// 	fmt.Println(err)
	// } else {
	// 	fmt.Println("Id:", user.Id, "Name:", user.Name)
	// }

	// user, err = um.GetUser(10)
	// if err != nil {
	// 	fmt.Println(err)
	// } else {
	// 	fmt.Println("Id	:", user.Id, "Name:", user.Name)
	// }

	// No 4
	// circle := geometris.Circle{
	// 	Radius: 10,
	// }

	// rectangle := geometris.Rectangle{
	// 	Tinggi: 10,
	// 	Lebar:  5,
	// }

	// area := []geometris.Area{
	// 	circle,
	// 	rectangle,
	// }

	// totalArea := geometris.Kalkulator(area)
	// fmt.Println("Total Area:", totalArea)
}
