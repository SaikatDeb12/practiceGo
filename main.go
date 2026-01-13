package main

import "fmt"

// import "math"


// func task(){
// 	for i :='a'; i<'z'; i++{
// 		fmt.Print(i," ")
// 	}
// 	fmt.Println()
// }
//
// func task2(){
// 	for i :=1; i<10; i++{
// 		fmt.Print(i, " ")
// 	}
// 	fmt.Println()
// }


// func useChan(c chan int){
// 	c <- 10
// 	fmt.Println("here")
// 	c <- 20
// 	close(c)
// }
//
// func useChan2(c chan int){
// 	for i:=1; i<10; i++{
// 		c <- i
// 	}
// 	close(c)
// }

func GetItem(slice []int, index int) int {
	len:=len(slice)
	if(ind<0 or ind>=len){
		return -1
	}
   return slice[index]
}

// SetItem writes an item to a slice at given position overwriting an existing value.
// If the index is out of range the value needs to be appended.
func SetItem(slice []int, index, value int) []int {
	if(index==-1){
		slice = append(slice, value)
		return slice
	}
	slice[ind]=value
	return slice
}

// PrependItems adds an arbitrary number of values at the front of a slice.
func PrependItems(slice []int, values ...int) []int {

}

// RemoveItem removes an item from a slice by modifying the existing slice.
func RemoveItem(slice []int, index int) []int {
	panic("Please implement the RemoveItem function")
}



func main(){
	// c := make(chan int)
	// go useChan(c)
	// // fmt.Println(c)
	// fmt.Println(<-c)
	// fmt.Println(<-c)
	//
	// c2 := make(chan int)
	// go useChan2(c2)
	// for each := range(c2){
	// 	fmt.Println(each)
	// }



	// go task2()
	// time.Sleep(2*time.Second)


	// go task(123)
	// go task(456)
	// time.Sleep(2*time.Second)


	// var a int=6
	// fmt.Println(a)
	// fmt.Printf("type of a : %T\n", a)
	// find(2, 3, 4, 4, 1)

	// a := [5]int{76, 77, 78, 79, 80}
	// b := a[1:4]
	// fmt.Println(b)
}

// func main(){
	// b :=[...]int{6, 7, 9}
// 	ch := 1
// 	switch ch {
// 	case 1:
// 		fmt.Println("Case 1")
// 		fmt.Println("Case 1 of 2nd line")
// 	case 2:
// 		fmt.Println("Case 2")
// 		fmt.Println("Case 2 of 2nd line")
// 	default:
// 		fmt.Println("default")
// 	}
// }
