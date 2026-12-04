package cmd

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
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

var CountRotatedCmd = &cobra.Command{
	Use:   "count-rotated",
	Short: "Counts the number of squares at any rotation among a grid of # and . characters",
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

		squares := map[Square]bool{}
		for start := range trees {
			for rot90 := range trees {
				if rot90 == start {
					continue
				}
				if rot90.X < start.X {
					continue
				}
				if rot90.Y < start.Y {
					continue
				}

				deltaX := rot90.X - start.X
				deltaY := rot90.Y - start.Y

				rot180 := Point{
					rot90.X - deltaY,
					rot90.Y + deltaX,
				}
				_, found := trees[rot180]
				if !found {
					continue
				}

				rot270 := Point{
					rot180.X - deltaX,
					rot180.Y - deltaY,
				}
				_, found = trees[rot270]
				if !found {
					continue
				}

				points := []Point{
					start,
					rot90,
					rot180,
					rot270,
				}

				slices.SortFunc(points, func(a, b Point) int {
					dx := a.X - b.X
					if dx != 0 {
						return dx
					}

					return a.Y - b.Y
				})

				square := Square{
					points[0],
					points[1],
					points[2],
					points[3],
				}
				squares[square] = true
			}
		}

		log.Printf("Map contains %d squares", len(squares))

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

type Square struct {
	A Point
	B Point
	C Point
	D Point
}

func init() {
	RootCmd.PersistentFlags().StringP("input", "i", "", "path to input file")
	RootCmd.MarkPersistentFlagRequired("input")

	RootCmd.AddCommand(CountCmd)
	RootCmd.AddCommand(CountRotatedCmd)
}
