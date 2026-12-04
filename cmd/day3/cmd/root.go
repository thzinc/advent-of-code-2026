package cmd

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Short: "Identify patterns among a grid of trees",
}

var CountCmd = &cobra.Command{
	Use:   "count",
	Short: "Counts the number of grid-aligned squares among a grid of # and . characters",
	RunE: func(cmd *cobra.Command, args []string) error {
		inputPath := cmd.Flag("input").Value.String()

		input, err := os.Open(inputPath)
		if err != nil {
			return fmt.Errorf("failed to read input file %s: %w", inputPath, err)
		}
		defer input.Close()

		trees := map[Point]bool{}
		table := [][]bool{}

		scanner := bufio.NewScanner(input)

		for scanner.Scan() {
			y := len(table)
			line := strings.Split(scanner.Text(), "")
			row := []bool{}
			for x, char := range line {
				tree := char == "#"
				row = append(row, tree)
				if tree {
					trees[Point{x, y}] = true
				}
			}
			table = append(table, row)
		}
		err = scanner.Err()
		if err != nil {
			return err
		}

		boundingBoxes := map[BoundingBox]bool{}
		for start := range trees {
			row := table[start.Y]
			for x := start.X + 1; x < len(row); x++ {
				topRightTree := row[x]
				if topRightTree {
					end := Point{
						X: x,
						Y: start.Y + x - start.X,
					}
					if end.Y < len(table) {
						bottomRightTree := table[end.Y][start.X]
						bottomLeftTree := table[end.Y][end.X]
						if bottomRightTree && bottomLeftTree {
							boundingBox := BoundingBox{
								From: start,
								To:   end,
							}
							boundingBoxes[boundingBox] = true
						}
					}
				}
			}
		}

		log.Printf("Map contains %d squares", len(boundingBoxes))

		return nil
	},
}

type Point struct {
	X int
	Y int
}

type BoundingBox struct {
	From Point
	To   Point
}

func init() {
	RootCmd.PersistentFlags().StringP("input", "i", "", "path to input file")
	RootCmd.MarkPersistentFlagRequired("input")

	RootCmd.AddCommand(CountCmd)
}
