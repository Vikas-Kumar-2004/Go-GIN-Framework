package models

// Album struct
type Album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

/* json: "" tells ;“Use this name when converting between Go and JSON”

// Go converts struct → JSON(Response)
//Because of tags:{ "id": "1", "title": "Blue Train", "artist": "John Coltrane", "price": 56.99}

 Without tags:{"ID": "1","Title": "Blue Train"} 

 2. JSON → Go (Request) :c.BindJSON(&album)

 Client sends:{"id": "1","title": "Test"}
Go uses tags to match:"id" → ID  ,"title" → Title

*/



// In-memory data
var Albums = []Album{
	{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
	{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
	{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
}
