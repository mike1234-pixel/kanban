# Go Quiz

Recall questions on the syntax in `LEARNING_GO.md`. Try answering before opening each answer.

## Basics

### Packages and imports

**1.** What package name does a Go program's entry point use?

- [x] `main`
- [ ] `app`
- [ ] `start`
- [ ] `index`

<details><summary>Answer</summary>

`go run .` looks for **`package main` with a `func main()`** and starts there.

Example: `backend/main.go` is `package main`. Every other folder (`store`, `handlers`) has its own name and can only be imported, not run.
</details>

**2.** What does `_` in front of an import mean?

- [ ] Import it but keep its names private
- [ ] Import it only in tests
- [ ] Import it under the name `_`, used as `_.Open`
- [x] Import it only for its side effects, e.g. a driver

<details><summary>Answer</summary>

Example: `import _ "github.com/lib/pq"`. You never write `pq.Something`, but importing it **registers the `postgres` driver**, so `sql.Open("postgres", …)` works.

Without the `_`, Go refuses to compile, because unused imports are an error.
</details>

### `//go:embed`

**2a.** What does `//go:embed migrations/*.sql` do?

- [ ] Runs the migration files when the program starts
- [x] Builds the files into the compiled program
- [ ] Imports the files as Go code
- [ ] Copies the files next to the binary when it's built

<details><summary>Answer</summary>

The `.sql` files become part of the binary, in the `migrations` variable. **The compiled API carries its own migrations**, so it runs anywhere without the folder beside it.

It doesn't run anything: `goose.Up` does that, reading the files from `migrations`.
</details>

**2b.** What type does the variable under `//go:embed migrations/*.sql` have, and what is it?

- [ ] `[]string`, the file names
- [ ] `string`, the files joined together
- [ ] `*os.File`, an open file on disk
- [x] `embed.FS`, a read-only folder of files inside the binary

<details><summary>Answer</summary>

`var migrations embed.FS` acts like a folder: goose lists and reads `migrations/00001_initial_schema.sql` from it. **Read-only**, because it's part of the compiled program, not the disk.

(`string` or `[]byte` work too, but only for embedding a single file.)
</details>

### Tools in `go.mod`

**2c.** What does a `tool` line in `go.mod` do?

- [ ] Builds the program into the API binary
- [x] Pins a command-line program's version to this project
- [ ] Installs the program globally on your machine
- [ ] Marks a package as only used in tests

<details><summary>Answer</summary>

`tool github.com/sqlc-dev/sqlc/cmd/sqlc` pins sqlc v1.31.1, like a `devDependency` in `package.json`. **Everyone on the project runs the same version**, and nothing is installed globally.
</details>

**2d.** How do you run a tool pinned in `go.mod`?

- [ ] `sqlc generate`
- [ ] `go run sqlc generate`
- [x] `go tool sqlc generate`
- [ ] `go get sqlc generate`

<details><summary>Answer</summary>

`go tool` runs the version in `go.mod`. Plain `sqlc generate` would need a **global install**, and that version could differ from the project's (the machine here doesn't have one: `sqlc not found`).
</details>

### `go vet`

**101.** What does `go vet` find that the compiler doesn't?

- [ ] Syntax errors, like a missing `}`
- [ ] Tests that fail
- [x] Code that compiles but is probably a bug
- [ ] Packages missing from `go.mod`

<details><summary>Answer</summary>

`fmt.Printf("%d", "not a number")` **compiles, but `%d` expects a number**. `go vet` reports it; the compiler doesn't. The project's hook runs it after every Go edit.
</details>

### Exported vs unexported

**3.** What makes a name visible outside its package?

- [ ] Adding the `export` keyword
- [ ] Starting it with an underscore
- [x] Starting it with a capital letter
- [ ] Listing it in `go.mod`

<details><summary>Answer</summary>

There's no `public`/`private` keyword: **the first letter decides**.

Example: in package `store`, `ErrEmailTaken` can be used as `store.ErrEmailTaken` from `handlers`. A lowercase `uniqueViolation` can only be used inside `store`.
</details>

**4.** Why can't `encoding/json` see a lowercase struct field?

- [ ] Lowercase fields can't hold strings
- [x] It's unexported, and `encoding/json` is another package
- [ ] It needs a `json` struct tag first
- [ ] JSON keys must be capitalised

<details><summary>Answer</summary>

`encoding/json` reads your struct from outside your package, so it follows the same rule as any other package: **lowercase names are hidden**.

Example: `type Board struct { title string }` encodes as `{}`. No error, the field is just missing.
</details>

### Variables

**5.** What's the difference between `x := 5` and `var x int`?

- [x] `:=` declares and assigns; `var x int` declares with zero value `0`
- [ ] `:=` assigns only; `var x int` declares and assigns `5`
- [ ] `:=` makes a constant; `var x int` makes a variable
- [ ] They're identical; `var` is just older

<details><summary>Answer</summary>

Example: `count := 5` makes an `int` set to `5`, with **the type worked out from the value**. `var count int` makes an `int` set to `0`.

Use `:=` when you have a value now; `var` when you'll fill it in later, like `var c models.Card` before `Scan(&c.ID, …)`.
</details>

**6.** Where can't you use `:=`?

- [ ] Inside `for` loops
- [ ] Inside `if` statements
- [ ] Inside methods
- [x] At package level, outside functions

<details><summary>Answer</summary>

`:=` only works inside functions. **At package level, every declaration starts with a keyword** (`var`, `const`, `func`, `type`).

Example: `var dummyHash, _ = bcrypt.GenerateFromPassword(…)` in `auth.go` is at package level, so it uses `var`.
</details>

### Zero values

**7.** What is a zero value?

- [ ] The value `0`, for every type
- [ ] A variable that holds nothing, like `undefined`
- [x] The value Go gives a variable you don't set
- [ ] The first value a function returns

<details><summary>Answer</summary>

Example: `var n int` is `0`, not undefined. `var c models.Card` is a card with every field empty.

There's no `undefined` like in TypeScript: **every variable always has a usable value**.
</details>

**8.** What are the zero values of `int`, `string` and `bool`?

- [ ] `nil`, `nil` and `nil`
- [x] `0`, `""` and `false`
- [ ] `0`, `nil` and `false`
- [ ] `0`, `" "` and `nil`

<details><summary>Answer</summary>

Example: `var c models.Card` gives `c.Order == 0`, `c.Title == ""`.

That's why `GetCardByID` can return `models.Card{}` for "not found": the handler checks **`card.ID == ""`**.
</details>

**9.** What is the zero value of a pointer, slice, map or error?

- [x] `nil`
- [ ] `0`
- [ ] An empty value, e.g. `[]`
- [ ] `undefined`

<details><summary>Answer</summary>

These types **point to something**, and `nil` means they don't point to anything yet.

Example: `var err error` is `nil`, meaning no error. `var m map[string]int` is `nil`, so writing to it panics.
</details>

### Constants

**10.** What keyword declares a value that can never change?

- [x] `const`
- [ ] `let`
- [ ] `final`
- [ ] `var`

<details><summary>Answer</summary>

Example: `const uniqueViolation = "23505"`. Trying `uniqueViolation = "x"` **won't compile**.

It gives a magic value a name, so code reads `pqErr.Code == uniqueViolation` instead of `== "23505"`.
</details>

### Multiple return values

**11.** By convention, which return value is the error?

- [ ] The first one
- [ ] The second one
- [ ] Any; it's named `err`
- [x] The last one

<details><summary>Answer</summary>

Example: `func (s *PostgresStore) GetBoard(…) (models.Board, error)`.

Because it's always last, **anyone reading `x, err := f()` knows where to look** without checking the function.
</details>

**12.** How do you ignore a return value you don't need?

- [ ] Assign it to `nil`
- [ ] Leave it out of the left side
- [x] Assign it to `_`
- [ ] Assign it to `ignore`

<details><summary>Answer</summary>

Go won't compile if you declare a variable and never use it. **`_` throws the value away.**

Example: `res, _ := …` would ignore an error, which is rarely a good idea. `for _, card := range cards` ignores the index, which is common.
</details>

### `if` and `for`

**13.** In `if err := f(); err != nil { }`, where can you use `err`?

- [ ] Anywhere in the function
- [x] Only inside the `if` (and any `else`)
- [ ] Only on the next line
- [ ] Anywhere in the file

<details><summary>Answer</summary>

Example: `if err := tx.Commit(); err != nil { return err }`. After the closing `}`, `err` **no longer exists**.

That keeps a short-lived variable from leaking into the rest of the function and clashing with other `err`s.
</details>

**14.** How many loop keywords does Go have?

- [x] One: `for`
- [ ] Two: `for` and `while`
- [ ] Three: `for`, `while` and `do`
- [ ] None: you use `range`

<details><summary>Answer</summary>

`for` does every loop job:

- `for i := 0; i < 3; i++ { }`: a counting loop
- `for rows.Next() { }`: a `while` loop
- `for { }`: forever

**One keyword, three forms.**
</details>

**15.** How do you loop over every element of a slice with its index?

- [ ] `for item in items { }`
- [ ] `items.forEach((item, i) => { })`
- [ ] `for (i = 0; item of items) { }`
- [x] `for i, item := range items { }`

<details><summary>Answer</summary>

Example: for `cards := []string{"a", "b"}`, the loop runs with `i = 0, item = "a"` then `i = 1, item = "b"`.

`for _, item := range cards` when you don't need **the index**, which is the usual case.
</details>

### `switch`

**63.** What happens after a matching `case` runs in a Go `switch`?

- [ ] It falls through into the next case
- [ ] It checks the remaining cases too
- [x] The `switch` ends; no `break` needed
- [ ] The `default` case runs as well

<details><summary>Answer</summary>

**Go never falls through.** In the handler, `case errors.Is(err, store.ErrNotFound):` writes the `404` and the `switch` is done; the `403` case never runs. In TypeScript, forgetting `break` would run the next case too.
</details>

**64.** What does `switch {` with no value after it do?

- [x] Runs the first `case` whose condition is true
- [ ] Switches on the zero value, `false`
- [ ] Runs every `case` that's true
- [ ] Nothing; it's a syntax error

<details><summary>Answer</summary>

Each `case` is **a true/false test**, a tidier `if … else if`. `case errors.Is(err, store.ErrNotFound):` → 404, `case errors.Is(err, store.ErrForbidden):` → 403, `case err != nil:` → 500.
</details>

### Type conversion

**16.** How do you convert a string to a byte slice?

- [ ] `s.bytes()`
- [ ] `byte[](s)`
- [x] `[]byte(s)`
- [ ] `bytes(s)`

<details><summary>Answer</summary>

Go never converts types for you; **you write the type as a function**.

Example: bcrypt works on bytes, so `bcrypt.GenerateFromPassword([]byte(payload.Password), …)`. `string(b)` turns bytes back into text.
</details>

## Types

### Structs

**17.** What happens to fields you leave out of a struct literal?

- [ ] They're `nil`
- [x] They get their zero values
- [ ] It's a compile error
- [ ] They're `undefined`

<details><summary>Answer</summary>

Example: `models.Card{Title: "Fix bug"}` gives `Description: ""` and `Order: 0`.

You **only write the fields you care about**; the rest are never undefined.
</details>

### Struct tags

**18.** What does the struct tag `json:"created_at"` do?

- [x] Sets the field's JSON key to `created_at`
- [ ] Sets the database column name
- [ ] Fills the field with the current time
- [ ] Makes the field required

<details><summary>Answer</summary>

Go names are `CreatedAt`, but JSON convention is `created_at`. **The tag maps one to the other**, both ways.

Example: `` CreatedAt time.Time `json:"created_at"` `` encodes as `"created_at": "2026-11-11T…"`, and decodes from it too.
</details>

**19.** Which struct tag keeps a field out of JSON completely?

- [ ] `json:"omitempty"`
- [ ] `json:"hidden"`
- [ ] `json:""`
- [x] `json:"-"`

<details><summary>Answer</summary>

Example: `` PasswordHash string `json:"-"` `` on `models.User`. Encoding **skips it**, so a response can never include the hash.

Decoding skips it too, so a client can't set it by sending `"PasswordHash"`.
</details>

### Anonymous structs and embedding

**20.** What is an anonymous struct, and when is it handy?

- [ ] A struct with no fields; handy as a placeholder
- [ ] A struct from another package
- [x] A struct with no name; handy when you need it once
- [ ] A struct that can hold any type

<details><summary>Answer</summary>

Example: `POST /users` needs a password, but `models.User` has no `Password` field. So the handler decodes into:

`` var payload struct { models.User; Password string `json:"password"` } ``

**A type you only need in one place doesn't need a name.**
</details>

**21.** What does embedding a type in a struct do?

- [ ] Copies the type's code into the file
- [x] Pulls its fields and methods into the outer struct
- [ ] Makes the outer struct inherit from it
- [ ] Hides the type's fields from JSON

<details><summary>Answer</summary>

Example: `payload` embeds `models.User`, so `payload.Name` and `payload.Email` work **as if they were declared on `payload`**.

It saves you copying every `User` field into the anonymous struct.
</details>

**22.** Is embedding the same as inheritance?

- [x] No; the outer struct contains it, it isn't one
- [ ] Yes; it's Go's word for inheritance
- [ ] Yes, but only for methods
- [ ] No; embedding only copies fields

<details><summary>Answer</summary>

Example: `payload` embeds `models.User`, but you **can't pass `payload` to a function that wants a `models.User`**. You pass `payload.User`.

It's composition: `payload` *has* a user inside it; it isn't one.
</details>

**22a.** `payload` embeds `models.User`. What are the two ways to read the user's `Name`?

- [ ] `payload.Name` or `payload->User.Name`
- [x] `payload.Name` or `payload.User.Name`
- [ ] `payload.User.Name` only
- [ ] `payload.Name` only

<details><summary>Answer</summary>

The embedded field's name **is its type's name**, `User`. So the full form is `payload.User.Name`.

`payload.Name` is the shortcut Go gives you, and it's what you'll usually write.
</details>

### Replacing an embedded method

**71.** `statusRecorder` embeds `http.ResponseWriter` and writes its own `WriteHeader`. What happens when a handler calls `Write`?

- [ ] It fails: `Write` isn't defined on `statusRecorder`
- [ ] It calls `WriteHeader` instead
- [ ] It writes nothing until `status` is set
- [x] It goes to the embedded `ResponseWriter`

<details><summary>Answer</summary>

Only `WriteHeader` is replaced. **Every other method still goes to the embedded value**, so `Header` and `Write` work as normal.
</details>

**72.** Why does step 11 wrap the `ResponseWriter` this way?

- [x] To record the status code the handler sends, so middleware can log it
- [ ] To make responses faster
- [ ] To add `Content-Type: application/json`
- [ ] To stop handlers writing twice

<details><summary>Answer</summary>

A plain `http.ResponseWriter` **doesn't let you read back the code** that was sent. The recorder saves it in `status` and then passes it on.
</details>

### Pointers

**23.** What do `&x` and `*T` mean?

- [ ] `&x`: value of `x`. `*T`: a copy of `T`
- [ ] `&x`: pointer type. `*T`: address of `T`
- [ ] `&x`: both `x`s. `*T`: every `T`
- [x] `&x`: address of `x`. `*T`: the type pointer to `T`

<details><summary>Answer</summary>

Example: `x := 5`, `p := &x`. `p` holds **the address where `x` lives**, and its type is `*int`.

The `*` in a type means "pointer to"; the `&` in front of a variable means "address of".
</details>

**24.** Why does `Decode(&user)` take a pointer?

- [ ] Because pointers are faster to send
- [ ] Because `user` might be `nil`
- [x] So it can fill in the original `user`
- [ ] So it can validate `user`

<details><summary>Answer</summary>

Go passes everything by copy. `Decode(user)` would fill **a copy that's thrown away**, leaving your `user` empty.

`Decode(&user)` gives it the address, so it writes into your variable. `Scan(&c.ID)` works the same way.
</details>

**25.** Why use `*int` instead of `int` for an optional field?

- [ ] `*int` holds bigger numbers
- [x] `nil` can mean missing; `0` might be a real value
- [ ] `int` can't be sent in JSON
- [ ] `*int` uses less memory

<details><summary>Answer</summary>

Example: `{"order": 0}` means "move to the top". `{}` means "don't change it". With `int`, **both decode to `0`** and look the same.

With `*int`, `{}` gives `nil` and `{"order": 0}` gives a pointer to `0`.
</details>

**25a.** `p` is a pointer. What does `*p` give you?

- [ ] The address of `p`
- [ ] A copy of the pointer
- [x] The value at the address `p` holds
- [ ] The type of `p`

<details><summary>Answer</summary>

Example: `x := 5`, `p := &x`. `*p` is **`5`**. Writing `*p = 10` changes `x` to `10`.

In a type, `*` means pointer; in front of a pointer variable, it means "go to the value".
</details>

**25b.** What happens if you read `*p` when `p` is `nil`?

- [ ] It returns `0`
- [ ] It returns `nil`
- [x] It panics
- [ ] It's a compile error

<details><summary>Answer</summary>

`nil` points to nothing, so **there's no value to read**.

Example: `var p *int`, then `fmt.Println(*p)` stops the program with `invalid memory address or nil pointer dereference`. Check `if p != nil` first.
</details>

### Arrays

**26.** What's the difference between an array and a slice?

- [x] An array has a fixed length; a slice can grow
- [ ] An array can grow; a slice has a fixed length
- [ ] An array holds one type; a slice holds any type
- [ ] They're the same; slice is the newer name

<details><summary>Answer</summary>

Example: `[3]int` holds **exactly 3**, and `[4]int` is a different type. `[]int` holds any number and grows with `append`.

You'll almost always use slices. Arrays mostly exist as what slices are built on.
</details>

**27.** What happens when you assign one array to another variable and change the copy?

- [ ] The original changes too; they share data
- [ ] It's a compile error
- [ ] Both become `nil`
- [x] The original doesn't change; arrays are copied

<details><summary>Answer</summary>

Example: `a := [3]int{1, 2, 3}`, `b := a`, `b[0] = 99`. `a` is still `[1 2 3]`: **`b` got its own copy** of every element.

Slices are different: `b := s` shares the same elements.
</details>

### Slices

**28.** Why must you write `cards = append(cards, c)`, not just `append(cards, c)`?

- [ ] `append` only works with `=`
- [ ] Otherwise `c` is added twice
- [x] `append` returns the new slice; it doesn't update the old variable
- [ ] `append` deletes the old slice

<details><summary>Answer</summary>

When the slice is full, `append` **makes a new, bigger array** and returns a slice pointing to it. Your old `cards` variable still points to the old one.

Writing `append(cards, c)` on its own won't compile, because Go rejects an unused result.
</details>

**29.** How do you get a slice's length?

- [ ] `s.length`
- [x] `len(s)`
- [ ] `s.len()`
- [ ] `size(s)`

<details><summary>Answer</summary>

Example: `cards := []string{"a", "b"}`, `len(cards)` is **`2`**.

It's a built-in function, not a method: `len(cards)`, not `cards.length` like in TypeScript.
</details>

**30.** What are a slice's length and capacity?

- [x] Length: elements in use. Capacity: room before `append` grows it
- [ ] Length: room in the array. Capacity: elements in use
- [ ] Length: bytes used. Capacity: maximum bytes
- [ ] They're always the same number

<details><summary>Answer</summary>

Example: `s := make([]int, 2, 5)` has 2 elements in use and **room for 3 more**. The next 3 `append`s reuse the array; the 4th makes a bigger one and copies everything.

Length is what you see; capacity is spare room.
</details>

**31.** Does slicing (`s[1:3]`) copy the elements? What follows from that?

- [ ] Yes; the new slice is independent
- [ ] Yes, but only the first element
- [ ] No; slicing deletes the other elements
- [x] No; it shares the array, so changes show in the original

<details><summary>Answer</summary>

Example: `a := []int{1, 2, 3}`, `b := a[0:2]`, `b[0] = 99`. Now **`a` is `[99 2 3]` too**.

A slice is a window onto an array, so two slices can share elements. `slices.Clone(a)` gives you a separate copy.
</details>

### Maps

**32.** How do you create an empty, usable map?

- [ ] `var m map[string]int`
- [ ] `new map[string]int`
- [x] `make(map[string]int)`
- [ ] `map[string]int(nil)`

<details><summary>Answer</summary>

`var m map[string]int` is `nil`, and **writing to it panics**. `make` creates the map so it can be written to.

Example: `ages := make(map[string]int)`, then `ages["Ada"] = 36` works.
</details>

**33.** How do you tell a missing key apart from a zero value?

- [ ] `m[key] == nil`
- [x] `v, ok := m[key]`; `ok` is false if missing
- [ ] `m.has(key)`
- [ ] `v := m[key]`; `v` is `undefined` if missing

<details><summary>Answer</summary>

Example: `ages := map[string]int{"Bo": 0}`. Both `ages["Bo"]` and `ages["Cy"]` give `0`.

`v, ok := ages["Cy"]` gives **`ok = false`**, so you know Cy isn't there, rather than being 0.
</details>

**34.** What happens if you write to a `nil` map?

- [x] It panics
- [ ] The map is created automatically
- [ ] It's ignored
- [ ] It's a compile error

<details><summary>Answer</summary>

A `nil` map has **no storage to write into**.

Example: `var ages map[string]int`, then `ages["Ada"] = 36` stops the program with `assignment to entry in nil map`. Reading a `nil` map is fine: it gives the zero value.
</details>

**35.** How do you remove a key from a map?

- [ ] `m[key] = nil`
- [ ] `m.remove(key)`
- [ ] `remove(m, key)`
- [x] `delete(m, key)`

<details><summary>Answer</summary>

Example: `delete(ages, "Ada")`. If `"Ada"` isn't there, **it does nothing**, so you don't need to check first.
</details>

**36.** In what order does `for k, v := range m` visit a map's keys?

- [ ] The order the keys were added
- [ ] Alphabetical order
- [x] A random order that can change between runs
- [ ] Reverse order

<details><summary>Answer</summary>

Go **deliberately randomises it**, so code can't rely on an order that might change.

Example: ranging over `{"Ada": 36, "Bo": 41}` might give Bo first one run and Ada first the next. Collect the keys, `sort` them, then loop over those.
</details>

### Sets: `map[K]struct{}`

**67.** How do you make a set in Go?

- [ ] With the built-in `set` type
- [x] A map whose values are `struct{}`
- [ ] A slice with no duplicates allowed
- [ ] A struct with one field per item

<details><summary>Answer</summary>

Go has **no set type**. The hub keeps `map[*Client]struct{}`: `clients[c] = struct{}{}` adds a client, `delete(clients, c)` removes it.
</details>

**68.** Why use `struct{}` as the value?

- [ ] Maps need a struct value
- [ ] It makes lookups faster
- [ ] It sorts the keys
- [x] It takes no memory, and shows the value means nothing

<details><summary>Answer</summary>

Only the keys matter in a set. **`struct{}` has no fields, so it uses no memory.** `map[*Client]bool` works too.
</details>

### Slices as a queue

**69.** What order does a queue use?

- [x] First in, first out
- [ ] Last in, first out
- [ ] Sorted by value
- [ ] Random

<details><summary>Answer</summary>

Jobs leave **in the order they arrived**: "email ada" is added first, so it's taken first with `queue[0]`, then removed with `queue = queue[1:]`.
</details>

**70.** Why does step 9 use a buffered channel instead of a slice as its queue?

- [ ] Slices can't grow
- [ ] Channels use less memory
- [x] A channel is safe for several goroutines at once; a slice isn't
- [ ] A slice can't remove from the front

<details><summary>Answer</summary>

Handlers add jobs and workers take them, **all in different goroutines**. A slice would need a mutex; a channel already handles that.
</details>

### Choosing a data structure

**37.** When would you use a struct, a slice and a map?

- [ ] Struct: ordered list. Slice: lookup by key. Map: named fields
- [x] Struct: named fields. Slice: ordered list. Map: lookup by key
- [ ] Struct: lookup by key. Slice: named fields. Map: ordered list
- [ ] Struct: any data. Slice: numbers only. Map: strings only

<details><summary>Answer</summary>

Examples from this codebase:

- **Struct:** `models.Card` with `ID`, `Title`, `Order`.
- **Slice:** `[]models.Card` for a column's cards, in order.
- **Map:** `colMap[c.ID]` to find a column by its ID in one step, without looping.
</details>

**38.** Which are copied when assigned, and which are shared: struct, array, slice, map?

- [x] Copied: struct, array. Shared: slice, map
- [ ] Copied: slice, map. Shared: struct, array
- [ ] All four are copied
- [ ] All four are shared

<details><summary>Answer</summary>

Example: `b := a` with a struct gives **two separate cards**; changing `b.Title` leaves `a` alone. With a map, `b := a` gives **two names for one map**; `b["x"] = 1` shows in `a`.

That's why passing a map to a function lets it change your map.
</details>

### `any`

**39.** What does `any` mean?

- [ ] A value that can be `nil`
- [ ] Any number type
- [ ] A value whose type is decided at compile time
- [x] A value of any type; short for `interface{}`

<details><summary>Answer</summary>

Example: `var v any = "hello"`, then `v = 42`. Both work, because **`any` accepts every type**.

The cost: you have to check the type (a type assertion) before you can use the value. It's like `unknown` in TypeScript.
</details>

### Type assertions

**40.** What does `v, ok := x.(models.User)` do?

- [ ] Converts `x` into a `models.User`
- [ ] Checks if `v` is a `models.User`
- [x] Checks if `x` holds a `models.User`; gives it back and `ok`
- [ ] Creates a new `models.User` from `x`

<details><summary>Answer</summary>

Example: `userFromContext` gets `any` back from `ctx.Value(userKey)`. `user, ok := v.(models.User)` **checks it really is a user** before using it.

If it is, `ok` is `true` and `user` is Ada. If not, `ok` is `false` and `user` is an empty `models.User{}`.
</details>

**41.** Why use the `, ok` form of a type assertion?

- [ ] Without it, `v` is always `nil`
- [x] Without it, a wrong type panics
- [ ] Without it, the code doesn't compile
- [ ] It makes the assertion faster

<details><summary>Answer</summary>

Example: `n := v.(int)` when `v` holds `"hello"` **stops the program with a panic**.

`n, ok := v.(int)` gives `ok = false` instead, and the code can return an error like `401`.
</details>

### Generics

**104.** In `func First[T any](items []T) T`, what is `T`?

- [ ] A type called `T`, defined elsewhere
- [ ] Always a string
- [x] A stand-in for whichever type you pass in
- [ ] A pointer to the slice

<details><summary>Answer</summary>

`First([]string{"a"})` returns a `string`, and `First([]int{1})` returns an `int`. **Go still checks the types**, which it couldn't do if the function took and returned plain `any`.
</details>

## Functions and methods

### Parameters that share a type

**42.** What does `func f(tokenHash, userID string)` mean?

- [x] Both are strings
- [ ] `tokenHash` has no type
- [ ] `tokenHash` is `any`
- [ ] `userID` is optional

<details><summary>Answer</summary>

Example: `func (s *PostgresStore) CreateSession(ctx context.Context, tokenHash, userID string, …)`.

`tokenHash, userID string` is **shorthand for `tokenHash string, userID string`**: the type applies to every name before it.
</details>

### Methods and receivers

**43.** What is a receiver?

- [ ] A function's return value
- [ ] A channel that gets messages
- [ ] The parameter a callback receives
- [x] The value a method is attached to

<details><summary>Answer</summary>

Example: in `func (h *UserHandler) CreateUser(w, r)`, `h` is the receiver. Inside, **`h.Store` reaches the handler's store**.

It's like `this` in a TypeScript class method, but named and written explicitly.
</details>

**44.** What's the difference between a pointer receiver and a value receiver?

- [ ] Pointer receiver: a copy. Value receiver: the original
- [ ] Pointer receivers can't change fields
- [x] Pointer receiver: the original. Value receiver: a copy
- [ ] Value receivers are only for interfaces

<details><summary>Answer</summary>

Example: `func (c Counter) Add()` changes **a copy**, so `c.n++` is lost when it returns. `func (c *Counter) Add()` changes **the original**.

Handler methods use pointer receivers too, even though they don't change anything: it's the usual default for structs, and it avoids copying the struct on each call.
</details>

### Functions as values

**45.** In `mux.HandleFunc("POST /users", userHandler.CreateUser)`, why is there no `()` after `CreateUser`?

- [ ] Methods never use `()` in Go
- [x] It's passed as a value to call later; `()` would call it now
- [ ] The router adds the `()` itself
- [ ] `()` is only for functions with parameters

<details><summary>Answer</summary>

Example: `mux.HandleFunc("POST /users", userHandler.CreateUser)` gives the router **the function itself**. The router calls it with `(w, r)` each time a request arrives.

`userHandler.CreateUser()` would try to run it right now, at startup, with no request.
</details>

**46.** What is a closure?

- [x] A function that uses variables from the code around it
- [ ] A function that closes a connection
- [ ] A function that runs when the program ends
- [ ] A function with no return value

<details><summary>Answer</summary>

Example: `protected := func(h http.HandlerFunc) http.Handler { return authHandler.RequireAuth(h) }`. The function **uses `authHandler` from `main`**, even though it's not a parameter.

Same as a TypeScript arrow function using a variable from outside it.
</details>

### `defer`

**47.** When does a deferred call run?

- [ ] At the end of the current line
- [ ] When the program exits
- [ ] After a 1-second delay
- [x] When the surrounding function returns

<details><summary>Answer</summary>

Example: `defer rows.Close()` near the top of `GetCards`. Whether the function returns normally or on an error, **`rows.Close()` runs just before it exits**.

If there are several defers, they run in reverse order.
</details>

**48.** Where should `defer rows.Close()` go?

- [ ] At the end of the function
- [ ] Before the query runs
- [x] Right after successfully getting `rows`
- [ ] Inside the `for rows.Next()` loop

<details><summary>Answer</summary>

Example:

`rows, err := s.db.QueryContext(…)`
`if err != nil { return nil, err }`
`defer rows.Close()`

**After the error check**, because if the query failed, `rows` is `nil` and there's nothing to close.
</details>

## Interfaces

**49.** How does a type satisfy an interface in Go?

- [ ] With the `implements` keyword
- [x] By having all its methods; it's automatic
- [ ] By embedding the interface
- [ ] By having the same fields

<details><summary>Answer</summary>

Example: `PostgresStore` has every method `Store` lists, so **it's a `Store` automatically**. The fake store in `handlers_test.go` is one too.

No `implements Store` line is needed; Go checks the methods.
</details>

**50.** Why do handlers depend on the `Store` interface rather than `*PostgresStore`?

- [x] So tests can pass in a fake store
- [ ] Because interfaces are faster
- [ ] Because `*PostgresStore` is unexported
- [ ] So handlers can write SQL

<details><summary>Answer</summary>

Example: `BoardHandler{Store: dbStore}` accepts anything with the `Store` methods. Tests pass a **fake `testStore`** instead, so they run without Postgres.

The handler can't tell the difference, which is the point.
</details>

**50a.** Which two design patterns does the `Store` interface give us?

- [ ] Singleton and factory
- [ ] Middleware and decorator
- [x] Repository and dependency injection
- [ ] Worker pool and observer

<details><summary>Answer</summary>

**Repository:** all data access sits behind `Store`, so handlers never see SQL. **Dependency injection:** handlers are given a `Store` (`CardHandler{Store: dbStore}`) instead of making one, so tests can give them a fake.
</details>

**50b.** What's a test double?

- [ ] A test that runs twice to catch flaky failures
- [x] A stand-in for a real dependency, like the fake store
- [ ] A copy of the database used only by tests
- [ ] A second assertion that checks the first

<details><summary>Answer</summary>

Example: `testStore` and `memCardStore` stand in for `PostgresStore`, so handler tests **run without a database**. Dependency injection is what lets you swap one in.
</details>

### Small interfaces: `*sql.DB` or `*sql.Tx`

**65.** Why can `requireBoardRole(ctx, q querier, …)` be given both `s.db` and `tx`?

- [ ] `*sql.Tx` embeds `*sql.DB`
- [x] Both have the one method `querier` asks for
- [ ] Go converts one into the other automatically
- [ ] `querier` is another name for `any`

<details><summary>Answer</summary>

`querier` only asks for `QueryRowContext`. **`*sql.DB` and `*sql.Tx` both have it**, so both satisfy it, with no `implements` keyword, just like `*PostgresStore` satisfies `Store`.
</details>

**66.** Inside `MoveCard`, why run the role lookup on `tx` rather than `s.db`?

- [ ] `s.db` can't run a `SELECT` with a `JOIN`
- [ ] It makes the query faster
- [ ] `s.db` is closed while a transaction is open
- [x] So the lookup is part of the same transaction

<details><summary>Answer</summary>

`s.db` would borrow **a different connection from the pool**, outside the transaction. On `tx`, the lookup runs on the same connection, after the card's `FOR UPDATE` lock, and is part of the same commit or rollback.
</details>

## Errors

**51.** What does a `nil` error mean?

- [ ] An unknown error
- [ ] The error was ignored
- [ ] The function panicked
- [x] Success

<details><summary>Answer</summary>

Example: `board, err := s.GetBoard(…)`. If `err == nil`, **`board` is safe to use**. If not, don't trust `board`.

It's why almost every call is followed by `if err != nil`.
</details>

**52.** Go has no exceptions. How do errors travel up the call chain?

- [ ] They're thrown and caught with `try/catch`
- [ ] They're logged and the program stops
- [x] They're returned, and each caller checks `if err != nil`
- [ ] They're sent on a channel

<details><summary>Answer</summary>

Example: `MoveCard` returns an error from the `INSERT`. The handler **checks `if err != nil`** and returns `500`.

Nothing is thrown, so you can see every place an error can come from by reading the code.
</details>

**53.** What does `%w` do in `fmt.Errorf`?

- [ ] Writes the error to the log
- [x] Wraps the error so `errors.Is`/`As` can still find it
- [ ] Formats the error as a warning
- [ ] Replaces the error with a new one

<details><summary>Answer</summary>

Example: `fmt.Errorf("error during row iteration: %w", err)` gives a message with context, but **`errors.Is(err, …)` can still find the original** inside.

With `%v` instead, the original error would become plain text and couldn't be found.
</details>

**54.** What's the difference between `errors.Is` and `errors.As`?

- [x] `Is`: a specific value. `As`: a specific type, put in your variable
- [ ] `Is`: a specific type. `As`: a specific value
- [ ] `Is`: compares messages. `As`: converts to a string
- [ ] They're the same; `As` is newer

<details><summary>Answer</summary>

Example:

- `errors.Is(err, store.ErrEmailTaken)`: is this **that exact error**?
- `var pqErr *pq.Error; errors.As(err, &pqErr)`: is this **a Postgres error**? If so, `pqErr.Code` is now readable.
</details>

### `errors.As`

**102.** `err` holds a Postgres error. Why doesn't `err.Code` compile?

- [ ] The code is private to the Postgres driver
- [ ] `err` is a copy, so its fields are empty
- [x] `err` has type `error`, which only has `Error()`
- [ ] `Code` has to be read with `fmt.Println`

<details><summary>Answer</summary>

`error` is an interface, so **you can only use what the interface lists**, even though the real `*pq.Error` inside has `Code: "23505"`.

It's the same with `h.Store`: it holds a `*PostgresStore`, but a handler can't write `h.Store.db`.
</details>

**103.** Why does `errors.As(err, &pqErr)` need the second variable, `pqErr`?

- [x] It has the type that lets you read the error's fields
- [ ] It keeps a backup in case `err` is overwritten
- [ ] It stores the message to send to the client
- [ ] It records whether the check returned true or false

<details><summary>Answer</summary>

Go never changes a variable's type, so `err` stays an `error`. **`pqErr` holds the same error as a `*pq.Error`**, so `pqErr.Code` works.

`isUniqueViolation` uses it to spot `"23505"`, so signing up with `ada@example.com` twice gets a `409`, not a `500`.
</details>

### `panic` and `recover`

**105.** What does `recover()` do?

- [x] Stops a panic from ending the program
- [ ] Undoes a database transaction
- [ ] Restarts a goroutine that finished
- [ ] Retries the function that failed

<details><summary>Answer</summary>

It only works **inside a deferred function**. `net/http` does this for handlers, but step 9's worker goroutines will need their own, or one bad job could stop the API.
</details>

## Testing

**55.** How must test files and test functions be named?

- [ ] Files start `test_`; functions end `Test`
- [ ] Files are in a `tests/` folder; any function name
- [ ] Files end `.test.go`; functions start `it`
- [x] Files end `_test.go`; functions start `Test`

<details><summary>Answer</summary>

`go test` **only looks for these names**.

Example: `handlers_test.go` contains `func TestCreateBoard(t *testing.T)`. Name the function `CreateBoardTest` and it never runs, with no warning.
</details>

**56.** What's the difference between `t.Fatalf` and `t.Errorf`?

- [ ] `Fatalf` keeps going; `Errorf` stops the test
- [ ] `Fatalf` stops every test; `Errorf` only logs
- [x] `Fatalf` stops the test; `Errorf` keeps going
- [ ] They're the same

<details><summary>Answer</summary>

Example: if `CreateBoard` returns an error, the next checks would read a broken board, so use **`t.Fatalf` to stop**.

When checking several separate fields, `t.Errorf` reports every wrong one in a single run.
</details>

**57.** What does `./...` mean in `go test ./...`?

- [ ] Only the current folder
- [x] This folder and every folder below it
- [ ] The parent folder
- [ ] Every Go file on the computer

<details><summary>Answer</summary>

Example: from `backend/`, `go test ./...` runs the tests in `internal/handlers`, `internal/store` and **every other folder below**.

`go test .` would only run tests in `backend/` itself.
</details>

### Table-driven tests

**73.** What is a table-driven test?

- [ ] A test that reads its cases from a database table
- [x] One test that loops over a slice of cases, each run with `t.Run`
- [ ] A test for every row in a table
- [ ] A test that prints its results as a table

<details><summary>Answer</summary>

Example: a slice of `{name, role, want}` cases, **`{"viewer can't edit", "viewer", 403}`**, `{"editor can edit", "editor", 200}`, all checked by the same code.
</details>

**74.** What does adding a new case to a table-driven test take?

- [ ] A new test function
- [ ] A new `_test.go` file
- [ ] A new helper
- [x] One more line in the slice

<details><summary>Answer</summary>

The check is written once. **A new case is one struct in the slice**, e.g. `{"owner can edit", "owner", 200}`.
</details>

### `httptest.NewServer`

**75.** Why do WebSocket tests need `httptest.NewServer` rather than `httptest.NewRecorder`?

- [ ] The recorder doesn't support JSON
- [ ] The recorder only works with `GET`
- [x] A WebSocket needs a connection that stays open; a recorder only records one response
- [ ] `NewServer` is faster

<details><summary>Answer</summary>

`NewServer` starts **a real server on a free port** (`srv.URL`), so the test can connect and keep sending and receiving messages.
</details>

**76.** What should follow `srv := httptest.NewServer(handler)`?

- [ ] `srv.Start()`
- [x] `defer srv.Close()`
- [ ] `srv.Wait()`
- [ ] Nothing; it closes itself

<details><summary>Answer</summary>

The server keeps running until it's closed. **`defer srv.Close()` stops it when the test ends.**
</details>

## Concurrency

### `go func() { … }()`

**58.** What do the `()` at the end of `go func() { … }()` do?

- [ ] Wait for the goroutine to finish
- [x] Call the anonymous function, in a new goroutine
- [ ] Return the goroutine's result
- [ ] Pass the loop variable into the function

<details><summary>Answer</summary>

`func() { … }` only defines a function. **The `()` calls it**, and `go` in front makes that call run in a new goroutine.

Without the `()`, it won't compile: `go` needs a function call, not a function.
</details>

### `sync.WaitGroup`

**59.** What do `wg.Add(1)`, `wg.Done()` and `wg.Wait()` do?

- [ ] Start a goroutine, stop it, and restart it
- [ ] Lock, unlock, and wait for a lock
- [x] Count one more goroutine, mark one finished, pause until all have finished
- [ ] Send a value, receive it, and close the channel

<details><summary>Answer</summary>

Example: `TestUpdateCardConcurrent` calls `wg.Add(1)` 10 times, and each goroutine calls `wg.Done()` when its save is finished. **`wg.Wait()` pauses until the count is back to 0**, so the test only checks the results once all 10 saves are done.
</details>

**60.** Why call `wg.Add(1)` before `go`, not inside the goroutine?

- [ ] `Add` panics inside a goroutine
- [ ] Goroutines can't use variables from outside
- [ ] `Done` must come before `Add`
- [x] Otherwise `Wait` might run before the goroutine has been counted

<details><summary>Answer</summary>

A new goroutine may not start running straight away. If `Add` were inside it, `wg.Wait()` could see a count of 0 and **return before any goroutine had been counted**, so the test would check results that don't exist yet.
</details>

### `sync.Mutex`

**61.** Why does `memCardStore` lock around the read **and** the write, not just the write?

- [x] So no other save can read the old version between them
- [ ] Because a map can't be read without a lock
- [ ] So the write happens before the read
- [ ] Because `defer` only works with two calls

<details><summary>Answer</summary>

Example: with only the write locked, goroutines A and B both **read version 1**, both pass the check, and both save: two `200`s, a lost update.

Locking the read, check and write together makes them one step, like Postgres's `UPDATE … WHERE version = $n`.
</details>

**62.** Why should a struct with a `sync.Mutex` use pointer receivers?

- [ ] A mutex can't be used with value receivers at all
- [ ] Pointer receivers are faster
- [x] A value receiver gets a copy, and a copied mutex doesn't guard the original
- [ ] The mutex's zero value is `nil`

<details><summary>Answer</summary>

Example: with `func (s memCardStore) UpdateCard`, each call gets **its own copy of the struct, including its own unlocked mutex**. Every goroutine locks a different mutex, so nothing waits.

`func (s *memCardStore)` shares one mutex between all calls. `go vet` warns about copied mutexes.
</details>

### `select`

**77.** What does `select` do?

- [ ] Picks a random goroutine to run
- [ ] Reads every channel in order
- [ ] Chooses a row from the database
- [x] Waits on several channels and runs the case that's ready first

<details><summary>Answer</summary>

A client's write loop waits on **a message to send, the heartbeat ticker, and `ctx.Done()`**, and handles whichever comes first.
</details>

**78.** What does a `default` case change in a `select`?

- [x] If no case is ready, `default` runs straight away instead of waiting
- [ ] It runs after every other case
- [ ] It runs when a channel is closed
- [ ] It makes `select` wait for ever

<details><summary>Answer</summary>

Step 8: `case c.send <- msg:` or **`default:` (the buffer is full, so disconnect the client)**. One slow browser can't hold up everyone else.
</details>

### Timers and durations

**79.** What is `ticker.C`?

- [ ] The number of ticks so far
- [ ] A function to call every tick
- [x] A channel that receives a value at each tick
- [ ] The ticker's duration

<details><summary>Answer</summary>

Because it's a channel, **it can be a case in a `select`**: `case <-ticker.C:` sends a heartbeat every 30 seconds.
</details>

**80.** How do you measure how long a request took?

- [ ] `time.Duration(start)`
- [ ] `time.Now() - start`
- [ ] `time.Tick(start)`
- [x] `start := time.Now()`, then `time.Since(start)`

<details><summary>Answer</summary>

`time.Since(start)` returns a **`time.Duration`**, e.g. `12.4ms`. Step 11 logs it for every request.
</details>

### Cancelling with `context`

**81.** What does `context.WithTimeout(r.Context(), 2*time.Second)` give you?

- [ ] A context that starts after 2 seconds
- [x] A context that is cancelled after 2 seconds, plus a `cancel` function
- [ ] A copy of the request that retries for 2 seconds
- [ ] A timer channel

<details><summary>Answer</summary>

Calls given that `ctx`, like a database query, **stop after 2 seconds**. You still `defer cancel()` to free it early when you're done.
</details>

**82.** How does a goroutine find out its context was cancelled?

- [ ] It checks `ctx == nil`
- [ ] It gets a panic
- [ ] `cancel()` returns `true`
- [x] `<-ctx.Done()` receives

<details><summary>Answer</summary>

`ctx.Done()` is a channel that **receives once the context ends**. `ctx.Err()` then says why: `context.Canceled` or `context.DeadlineExceeded`.
</details>

### Graceful shutdown

**83.** What does `srv.Shutdown(ctx)` do?

- [ ] Kills the server at once
- [ ] Restarts the server
- [x] Refuses new requests and waits for the current ones to finish
- [ ] Closes the database

<details><summary>Answer</summary>

Requests already running **get to finish** (up to the context's timeout, e.g. 10 seconds), so no one gets a half-written response.
</details>

**84.** Why does step 13 need graceful shutdown?

- [x] A deploy stops the old server with `SIGTERM`; it should finish its work first
- [ ] Docker can't start a program without it
- [ ] HTTPS needs it
- [ ] It makes the binary smaller

<details><summary>Answer</summary>

Every deploy **stops the old server**. `signal.NotifyContext` turns `SIGTERM` into a cancelled context, so the server can finish requests and queued jobs before it exits.
</details>

## Packages for steps 8–14

### `json.Marshal` and `json.Unmarshal`

**85.** What does `json.Marshal(card)` return?

- [ ] It writes the JSON to the response
- [x] The JSON as `[]byte`, and an error
- [ ] A `models.Card`
- [ ] A JSON string printed to the terminal

<details><summary>Answer</summary>

You get **the bytes to keep**: send the same bytes to every client on a board, or store them in Redis. `json.NewEncoder(w)` writes to the response instead.
</details>

**86.** Why does `json.Unmarshal(data, &c)` take a pointer?

- [ ] JSON needs pointers
- [ ] It's faster
- [ ] To avoid copying `data`
- [x] So it can fill in your variable

<details><summary>Answer</summary>

Same reason as `Decode(&user)`: a function gets a copy of what you pass, so **only a pointer lets it change your `c`**.
</details>

### WebSockets: `coder/websocket`

**87.** What does `websocket.Accept(w, r, nil)` do?

- [x] Turns the HTTP request into a WebSocket connection
- [ ] Accepts a message from the browser
- [ ] Checks the user is logged in
- [ ] Starts a new server

<details><summary>Answer</summary>

The browser sends a normal HTTP request asking to switch. **`Accept` agrees, and returns a `conn`** you then `Read` and `Write` messages on.
</details>

**88.** How does the server learn a browser has gone?

- [ ] The browser sends a "goodbye" message every time
- [ ] The hub checks every hour
- [x] `Read`, `Write` or `Ping` returns an error
- [ ] Postgres tells it

<details><summary>Answer</summary>

A closed tab or lost Wi-Fi often sends nothing. **The next `Ping` or `Write` fails**, and that's the signal to remove the client from the hub.
</details>

### `log/slog`

**89.** What makes `slog` logging "structured"?

- [ ] Lines are indented
- [ ] Logs go to a database
- [ ] Each level has its own file
- [x] Each line is a message plus key–value pairs, e.g. as JSON

<details><summary>Answer</summary>

`logger.Info("request", "status", 500, "path", "/boards")` becomes JSON, so you can **search by field**: every line where `status` is 500.
</details>

**90.** What does `logger.With("request_id", id)` return?

- [ ] One log line
- [ ] The request's ID
- [x] A logger that adds `request_id` to every line it logs
- [ ] A new log file

<details><summary>Answer</summary>

Give that logger to the rest of the request and **every line it writes carries the same `request_id`**, so you can find all lines for one request.
</details>

### Redis: `go-redis`

**91.** What does `redis.Nil` mean?

- [ ] Redis is down
- [x] The key isn't there: a cache miss
- [ ] The value is an empty string
- [ ] The value was too large to store

<details><summary>Answer</summary>

It's a **sentinel error, not a failure**. Check it with `errors.Is(err, redis.Nil)`, then read from Postgres instead.
</details>

**92.** What does the `5*time.Minute` do in `rdb.Set(ctx, "board:b1", data, 5*time.Minute)`?

- [ ] Waits 5 minutes before saving
- [ ] Retries for 5 minutes
- [ ] Locks the key for 5 minutes
- [x] Deletes the key after 5 minutes

<details><summary>Answer</summary>

It's the key's **expiry time**. After 5 minutes Redis removes it, so the next read misses and loads fresh data from Postgres.
</details>

### Metrics: Prometheus client

**93.** What is the difference between a counter and a histogram?

- [ ] A counter is for errors; a histogram is for requests
- [x] A counter only goes up; a histogram records values like durations
- [ ] A counter resets every minute; a histogram doesn't
- [ ] They're the same, with different names

<details><summary>Answer</summary>

Counter: **requests served** (`Inc()` adds 1). Histogram: **how long each took**, so you can see how many were slow.
</details>

**94.** Where does a Prometheus metric get read from?

- [ ] The log file
- [ ] Postgres
- [x] An endpoint on the API, `GET /metrics`
- [ ] Redis

<details><summary>Answer</summary>

`promhttp.Handler()` serves **every registered metric as text** at `/metrics`. A Prometheus server reads that page every few seconds.
</details>

### Rate limiting: `x/time/rate`

**95.** What does `rate.NewLimiter(5, 10)` allow?

- [ ] 5 clients, 10 requests each
- [ ] 10 requests a second, 5 at once
- [x] 5 requests a second, up to 10 at once
- [ ] 5 requests every 10 seconds

<details><summary>Answer</summary>

The first number is **the steady rate**, the second **how many can come at once**. `lim.Allow()` returns `false` when the client is over.
</details>

**96.** What should the API respond when `lim.Allow()` is `false`?

- [ ] `403 Forbidden`
- [ ] `500 Internal Server Error`
- [ ] `409 Conflict`
- [x] `429 Too Many Requests`

<details><summary>Answer</summary>

**`429` means "slow down"**: the request was fine, there were just too many. `403` would mean the client may never do it.
</details>

### gRPC

**97.** Where do the Go types for a gRPC service come from?

- [ ] You write them by hand
- [ ] From the database schema
- [x] A tool generates them from the `.proto` file
- [ ] From the JSON the service sends

<details><summary>Answer</summary>

The `.proto` file describes `Notifier` and its messages; **the generated package (`pb`) has the Go types and interface**. Like sqlc generating Go from SQL.
</details>

**98.** In `string user_id = 1;`, what is `1`?

- [ ] The default value
- [ ] The maximum length
- [ ] The number of user IDs allowed
- [x] The field's number, used to identify it on the wire

<details><summary>Answer</summary>

gRPC sends **numbers instead of field names**, which keeps messages small. Never reuse a number once a field has had it.
</details>

## Building and deploying

### `go build`

**99.** What does `go build -o kanban .` produce?

- [x] One file that runs the API, with no Go needed on the server
- [ ] A folder of `.go` files
- [ ] A Docker image
- [ ] A zip of the source

<details><summary>Answer</summary>

**Everything is inside the one file**, including the migrations from `//go:embed`. Copy it to a server and run `./kanban`.
</details>

**100.** What does `GOOS=linux` do in `GOOS=linux go build`?

- [ ] Runs the build on a Linux server
- [ ] Makes the build faster
- [x] Builds a program for Linux, even on a Mac
- [ ] Installs Linux in Docker

<details><summary>Answer</summary>

Servers and Docker images are usually Linux. **`GOOS` picks the target operating system**, so you can build it from your Mac.
</details>
