package main

import (
    "fmt"                    
    "os"                   
    "strings"                
    "output-practice/ascii"  
)

func main() { 

    args := os.Args[1:] // grab all command line arguments, skipping the program name at index 0

    outputFileName := "" // will hold the filename if --output= flag is given, empty means print to terminal
    input := ""          // will hold the text to convert to ASCII art
    bannerName := "standard" // default banner, used when user doesn't specify one

    // exit early if too few or too many arguments were passed
    if len(args) < 1 || len(args) > 3 {
        fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
        return // stops the program immediately
    }

    // check if the first argument starts with "--output="
    if strings.HasPrefix(args[0], "--output=") {

        // strip the "--output=" prefix, keeping only the filename
        outputFileName = strings.TrimPrefix(args[0], "--output=")

        // exit if filename is empty (--output= with nothing after) or no input string given
        if outputFileName == "" {
			input = args[0]
			outputFileName = "" // keep empty so output goes to terminal, not a file
		
	  // valid filename was given but no input string followed it
		} else if len(args) < 2 {
			fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
        	return // stops the program immediately
		
		} else {
			input = args[1] // with flag present, input string is the second argument

		}

        // if a third argument exists, it's the banner name
        if len(args) == 3 {
            bannerName = args[2]
        }

    } else {
        // no flag given, so first argument is directly the input string
        input = args[0]

        // if a second argument exists, it's the banner name
        if len(args) == 2 {
            bannerName = args[1]
        }
    }

    // load the banner file and build the character map, returns error if file not found
    bannerMap, err := ascii.ReadBanner(bannerName)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }

    // convert input text to ASCII art using the loaded banner map
    output, err := ascii.Render(input, bannerMap)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }

    // decide where to send the output: file or terminal
    if outputFileName != "" {

        // create the file, or overwrite it if it already exists
        file, err := os.Create(outputFileName)
        if err != nil {
            fmt.Print("Error creating file:", err)
            return
        }

        defer file.Close() // guarantee file is closed when main() exits, even if an error occurs

        // write the ASCII art string into the file
        _, err = file.WriteString(output)
        if err != nil {
            fmt.Println("Error writing to file:", err)
            return
        }

    } else {
        // no output file specified, print ASCII art directly to terminal
        // using Print not Println because output already has \n at end of each line
        fmt.Print(output)
    }
}