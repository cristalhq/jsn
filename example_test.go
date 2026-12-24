package jsn_test

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/cristalhq/jsn"
)

func ExampleO() {
	j := jsn.O{
		"hello": "world",
		"do":    jsn.A{"go", "mod", "tidy"},
		"x":     jsn.N("123456.00000000000000000000000000000000000000001"),
	}

	fmt.Println(jsn.Indent(j))

	// Output:
	// {
	//   "do": [
	//     "go",
	//     "mod",
	//     "tidy"
	//   ],
	//   "hello": "world",
	//   "x": 123456.00000000000000000000000000000000000000001
	// }
}

func ExampleAO() {
	j := jsn.AO{
		{"a": 1},
		{"b": 2, "c": 3},
		{"d": jsn.O{"1": "2"}},
	}

	fmt.Println(jsn.Indent(j))

	// Output:
	// [
	//   {
	//     "a": 1
	//   },
	//   {
	//     "b": 2,
	//     "c": 3
	//   },
	//   {
	//     "d": {
	//       "1": "2"
	//     }
	//   }
	// ]
}

func ExampleN() {
	j := jsn.O{
		"x": 123456.00000000000000000000000000000000000000001,
		"y": jsn.N("123456.00000000000000000000000000000000000000001"),
		"z": "123456.00000000000000000000000000000000000000001",
	}

	fmt.Println(jsn.Indent(j))

	// Output:
	// {
	//   "x": 123456,
	//   "y": 123456.00000000000000000000000000000000000000001,
	//   "z": "123456.00000000000000000000000000000000000000001"
	// }
}

func ExampleF() {
	nums := []jsn.F{0, 1, 10, 10.12, -1, -1.23, -0.1}
	for _, f := range nums {
		fmt.Println(jsn.Indent(f))
	}

	// Output:
	// 0.0
	// 1.0
	// 10.0
	// 10.12
	// -1.0
	// -1.23
	// -0.1
}

func ExampleRaw() {
	j := jsn.O{
		"payload": jsn.Raw(`{"id":42}`),
	}

	fmt.Println(jsn.Indent(j))

	// Output:
	// {
	//   "payload": {
	//     "id": 42
	//   }
	// }
}

func ExampleIndent() {
	j := jsn.O{
		"x": 123456.00000000000000000000000000000000000000001,
		"y": jsn.O{
			"a": []int{1, 2, 3},
			"b": "ccc",
		},
	}

	fmt.Println(jsn.Indent(j))

	// Output:
	// {
	//   "x": 123456,
	//   "y": {
	//     "a": [
	//       1,
	//       2,
	//       3
	//     ],
	//     "b": "ccc"
	//   }
	// }
}

func ExampleEncode() {
	b, err := jsn.Encode(jsn.O{
		"id":     jsn.N("42"),
		"amount": jsn.F(12),
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(b))

	// Output:
	// {"amount":12.0,"id":42}
}

func ExampleEncodeString() {
	s, err := jsn.EncodeString(jsn.A{"go", "mod", "tidy"})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(s)

	// Output:
	// ["go","mod","tidy"]
}

func ExampleEncodeTo() {
	var buf bytes.Buffer
	if err := jsn.EncodeTo(&buf, jsn.O{"id": 42}); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(buf.String())

	// Output:
	// {"id":42}
}

func ExampleDecode() {
	var user struct {
		ID int `json:"id"`
	}

	if err := jsn.Decode(`{"id":42}`, &user); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(user.ID)

	if err := jsn.Decode([]byte(`{"id":43}`), &user); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(user.ID)

	// Output:
	// 42
	// 43
}

func ExampleDecodeAs() {
	type User struct {
		ID   jsn.N  `json:"id"`
		Name string `json:"name"`
	}

	user, err := jsn.DecodeAs[User](`{"id":9007199254740993,"name":"Bob"}`)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(user.ID, user.Name)

	users, err := jsn.DecodeAs[[]User]([]byte(`[{"id":42,"name":"Alice"}]`))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(users[0].ID, users[0].Name)

	// Output:
	// 9007199254740993 Bob
	// 42 Alice
}

func ExampleDecodeFrom() {
	var user struct {
		ID int `json:"id"`
	}
	if err := jsn.DecodeFrom(strings.NewReader(`{"id":42}`), &user); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(user.ID)

	// Output:
	// 42
}

func ExampleDecodeFromAs() {
	type User struct {
		ID int `json:"id"`
	}
	user, err := jsn.DecodeFromAs[User](strings.NewReader(`{"id":42}`))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(user.ID)

	// Output:
	// 42
}

func ExampleDecodeRelaxed() {
	var user struct {
		ID int `json:"id"`
	}
	const input = `{"id":42,"extra":true}`
	fmt.Println(jsn.Decode(input, &user) != nil)

	if err := jsn.DecodeRelaxed(input, &user); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(user.ID)

	// Output:
	// true
	// 42
}
