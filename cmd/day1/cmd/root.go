package cmd

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"

	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Short: "Identifies the three most and least common part numbers in the input file's list",
	RunE: func(cmd *cobra.Command, args []string) error {
		inputPath := cmd.Flag("input").Value.String()

		input, err := os.Open(inputPath)
		if err != nil {
			return fmt.Errorf("failed to read input file %s: %w", inputPath, err)
		}
		defer input.Close()

		countsByPartNumber := map[int]int{}

		scanner := bufio.NewScanner(input)
		for scanner.Scan() {
			line := scanner.Text()

			partNumber, err := strconv.Atoi(line)
			if err != nil {
				return fmt.Errorf("failed to parse %s as int: %w", line, err)
			}

			count := countsByPartNumber[partNumber]
			countsByPartNumber[partNumber] = count + 1
		}
		err = scanner.Err()
		if err != nil {
			return err
		}

		tuples := []Tuple{}
		for partNumber, count := range countsByPartNumber {
			tuples = append(tuples, Tuple{
				PartNumber: partNumber,
				Count:      count,
			})
		}

		slices.SortFunc(tuples, func(a, b Tuple) int { return b.Count - a.Count })

		a := tuples[0].PartNumber
		b := tuples[1].PartNumber
		c := tuples[2].PartNumber

		log.Printf("Top three part numbers: %d, %d, %d", a, b, c)

		log.Printf("Multiplied together: %d", a*b*c)

		x := tuples[len(tuples)-3].PartNumber
		y := tuples[len(tuples)-2].PartNumber
		z := tuples[len(tuples)-1].PartNumber

		log.Printf("Bottom three part numbers: %d, %d, %d", x, y, z)

		log.Printf("Multiplied together: %d", x*y*z)

		return nil
	},
}

type Tuple struct {
	PartNumber int
	Count      int
}

func init() {
	RootCmd.Flags().StringP("input", "i", "", "path to input file")
	RootCmd.MarkFlagRequired("input")
}
