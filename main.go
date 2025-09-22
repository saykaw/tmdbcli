package main

import (
	"flag"
	"fmt"
)

func main() {

	var nType = flag.String("type", "none", "The available arguments are: playing, popular, top, upcoming")
	flag.Parse()

	switch *nType {
	case "popular":
		fmt.Print("Displaying Popular Movies:\n")
		data := apiCall("https://api.themoviedb.org/3/movie/popular")
		fmt.Println(data)
	case "top":
		fmt.Print("Displaying Top Rated Movies:\n")
		data := apiCall("https://api.themoviedb.org/3/movie/top_rated")
		fmt.Println(data)
	case "upcoming":
		fmt.Print("Displaying Upcoming Movies:\n")
		data := apiCall("https://api.themoviedb.org/3/movie/upcoming")
		fmt.Println(data)
	case "playing":
		fmt.Print("Displaying Now Playing Movies:\n")
		data := apiCall("https://api.themoviedb.org/3/movie/now_playing")
		fmt.Println(data)
	}
}
