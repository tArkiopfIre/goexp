package main


const (

            englishHelloPrefix = "Hello, "
            spanishHelloPrefix = "Hola, "
            frenchHelloPrefix = "Bonjour, "

)
func Hello(name string, language string) string {
	if name == "" {
		name = "World"
	}
    return greetprefix(language) + name
    }
func greetprefix(language string) (prefix string) {

    switch language {
        case "Spanish":
            prefix = spanishHelloPrefix
        case "French":
            prefix = frenchHelloPrefix
        default:
            prefix = englishHelloPrefix
    }
	return
}

// func main() {
//     Hello("Elodie","Spanish")
// }
