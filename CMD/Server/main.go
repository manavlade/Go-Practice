package main

import (
	"go-practice/Internal/config"
	"go-practice/Internal/handlers"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {

	godotenv.Load()
	
	config.InitMongo();

	r := mux.NewRouter();

	r.HandleFunc("/users", handlers.CreateUser).Methods("POST");
	r.HandleFunc("/users", handlers.GetAllUsers).Methods("GET");
	r.HandleFunc("/users/{id}", handlers.GetUserByID).Methods("GET");
	r.HandleFunc("/users/{id}", handlers.UpdateUser).Methods("PUT");
	r.HandleFunc("/users/{id}", handlers.DeleteUser).Methods("DELETE");

	log.Println("Server running on: 8080")
	log.Fatal(http.ListenAndServe(":8080", r))




	/*
	// fmt.Println("Hello World")
	// code to add two numbers
	// var a, b int
	// fmt.Println("Enter two numbers")
	// fmt.Scan(&a, &b)
	// fmt.Println("The sum of", a, "and", b, "is", a+b)


	// code to check if number is + or -
	// var n int
	// fmt.Println("Enter a number")

	// fmt.Scan(&n)

	// if n > 0{
	// 	fmt.Println("+")
	// } else if (n < 0){
	// 	fmt.Println("-")
	// } else{
	// 	fmt.Println("0")
	// }


	// maximum element in array
	// var n int
	// fmt.Println("Enter a number")
	// fmt.Scan(&n)

	// for i := 0; i < n; i++ {
	// 	fmt.Println(i)
	// }

	//finding max element in an array

	//  arr := [] int{12,78,2,0,89,2,56,99}

	//  var currMax int= arr[0]

	//  for _, v := range arr{
	// 	if v > currMax {
	// 		currMax = v
	// 	}
	//  }
	//  fmt.Println(currMax)
	*/
	


	
}