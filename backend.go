package main

import (
	"errors"
	"math"
	"strconv"
	"unicode"
)

// === FORMULAS ===
type formula struct {
	name     string
	symbol   string
	constant float64
	unary    func(float64) float64
	binary   func(float64, float64) float64
	priority int
	notes    string
}

var formulas = map[string]formula{
	"+":      {"Sum", "+", math.NaN(), nil, func(n1 float64, n2 float64) float64 { return n1 + n2 }, 1, ""},
	"-":      {"Subtraction", "-", math.NaN(), nil, func(n1 float64, n2 float64) float64 { return n1 - n2 }, 2, ""},
	"*":      {"Multiplication", "*", math.NaN(), nil, func(n1 float64, n2 float64) float64 { return n1 * n2 }, 3, "Will apply automatically between two different nodes with no operation in between."},
	"/":      {"Division", "/", math.NaN(), nil, func(n1 float64, n2 float64) float64 { return n1 / n2 }, 4, ""},
	"pow":    {"Power", "pow", math.NaN(), nil, math.Pow, 0, ""},
	"sqrt":   {"Square root", "sqrt", math.NaN(), math.Sqrt, nil, 0, ""},
	"root":   {"Root", "root", math.NaN(), math.Sqrt, func(n1 float64, n2 float64) float64 { return math.Pow(n1, 1/n2) }, 0, "Returns square root if no second argument is provided."},
	"ln":     {"Natural logarithm", "ln", math.NaN(), math.Log, nil, 0, ""},
	"log":    {"Logarithm", "log", math.NaN(), math.Log, func(n1 float64, n2 float64) float64 { return math.Log10(n1) / math.Log10(n2) }, 0, "Returns natural logarithm if no second argument is provided."},
	"abs":    {"Absolute value", "abs", math.NaN(), math.Abs, nil, 0, ""},
	"sin":    {"Sine", "sin", math.NaN(), math.Sin, nil, 0, ""},
	"cos":    {"Cosine", "cos", math.NaN(), math.Cos, nil, 0, ""},
	"tan":    {"Tangent", "tan", math.NaN(), math.Tan, nil, 0, ""},
	"arcsin": {"Arcsine", "arcsin", math.NaN(), math.Asin, nil, 0, ""},
	"arccos": {"Arccosine", "arccos", math.NaN(), math.Acos, nil, 0, ""},
	"arctan": {"Arctangent", "arctan", math.NaN(), math.Atan, nil, 0, ""},
	"pi":     {"Pi", "pi", math.Pi, nil, nil, 0, ""},
	"e":      {"E", "e", math.E, nil, nil, 0, ""},
	"number": {"Number", "num", 0, nil, nil, 0, ""},
	"block":  {"Block", "block", math.NaN(), func(f float64) float64 { return f }, nil, 0, ""},
}

// === NODES ===

type node struct {
	parent *node
	child1 *node
	child2 *node
	symbol string
}

func (n node) String() string {
	var body, left, right string
	body = n.symbol
	if body == "" {
		return ""
	}
	if n.child1 != nil && n.child1.symbol != "" {
		left = n.child1.String() + " <-- "
	}
	if n.child2 != nil && n.child2.symbol != "" {
		right = " --> " + n.child2.String()
	}
	return left + body + right
}

func (n node) resolve() float64 {
	f := formulas[n.symbol]
	switch {
	case n.child1 == nil && n.child2 == nil:
		number, err := strconv.ParseFloat(n.symbol, FBITS)
		if err == nil {
			return number
		} else {
			return f.constant
		}
	case n.child1 != nil && n.child2 != nil && f.unary != nil:
		result := f.unary((*n.child1).resolve())
		if result < 1e-15 {
			return 0
		} else {
			return result
		}
	case n.child1 != nil && n.child2 != nil && f.binary != nil:
		result := f.binary((*n.child1).resolve(), (*n.child2).resolve())
		if result < 1e-15 {
			return 0
		} else {
			return result
		}
	default:
		return math.NaN()
	}
}

// === TREE NAVIGATION ===

type cursor struct {
	position *node
}

func (c *cursor) climb() {
	if c.position.parent == nil {
		var newNode node
		newNode.child1 = c.position
		newNode.symbol = "block"
		c.position.parent = &newNode
	}
	c.position = c.position.parent
}

func (c *cursor) nextArg() bool {
	if c.position.parent != nil {
		c.position = c.position.parent.child2
		return true
	} else {
		signal(errors.New("comma appeared where it shouldn't have"))
		return false
	}
}

func (c *cursor) addChildren(symbol string) {
	c.position.symbol = symbol
	var node1, node2 node
	c.position.child1 = &node1
	c.position.child2 = &node2
	c.position.child1.parent = c.position
	c.position.child2.parent = c.position
	c.position = c.position.child1
}

func (c *cursor) addSibling(symbol string) {
	// Let's copy our cursor into a new node
	var newNode node
	newNode.symbol = c.position.symbol
	newNode.child1 = c.position.child1
	newNode.child2 = c.position.child2
	if newNode.child1 != nil {
		newNode.child1.parent = &newNode
	}
	if newNode.child2 != nil {
		newNode.child2.parent = &newNode
	}

	// Now let's replace the original cursor with the node we want to create, and add the cursor's copy as its child
	c.position.symbol = symbol
	var arg2 node
	c.position.child1 = &newNode
	c.position.child2 = &arg2
	c.position.child1.parent = c.position
	c.position.child2.parent = c.position

	// Finally, let's move the cursor to its new position
	c.position = c.position.child2
}

func (c *cursor) pemdas(symbol string) {
	formula := formulas[symbol]

	if c.position.parent != nil && formula.priority < formulas[c.position.parent.symbol].priority {
		c.climb()
		c.addSibling(symbol)
	} else {
		c.addSibling(symbol)
	}
}

func (c *cursor) implement(word string) {
	if word == "" {
		c.addChildren("block")
	} else if isConstant(word) || isNumber(word) {
		c.position.symbol = word
		c.pemdas("*")
	} else {
		c.addChildren(word)
	}
}

func (c *cursor) close(word string) bool {
	var ok bool
	if isConstant(word) || isNumber(word) {
		c.position.symbol = word
		ok = true
	} else {
		signal(errors.New("\"" + word + "\" expects arguments!"))
		ok = false
	}
	return ok
}

func (c *cursor) handleNew() {
	if c.position != nil && c.position.symbol != "" {
		c.pemdas("*")
	}
}

func (c cursor) getTree() node {
	for c.position.parent != nil {
		c.position = c.position.parent
	}
	return *c.position
}

// === MISCELLANEOUS ===
const FBITS = 64

func signal(err error) {
	panic(err)
}

func isNumber(s string) bool {
	_, err := strconv.ParseFloat(s, FBITS)
	return err == nil
}

func isConstant(s string) bool {
	f, ok := formulas[s]
	return ok && !math.IsNaN(f.constant)
}

const AWAIT = 0
const SYMBOL = 1
const NUMBER = 2

func parse(s string) (node, error) {
	var mode byte
	var cursor cursor
	var word string

	var init node
	cursor.position = &init

	for _, r := range s {

		//fmt.Println()
		//fmt.Println("Processing", string(r))
		//fmt.Println("Started in mode", mode)

		if mode == AWAIT {
			word = ""
		}

		switch {

		case unicode.IsSpace(r):

		case unicode.IsLetter(r):
			switch mode {
			case AWAIT:
				cursor.handleNew()
				word = string(r)
				mode = SYMBOL
			case SYMBOL:
				word += string(r)
			case NUMBER:
				cursor.implement(word)
				word = string(r)
				mode = SYMBOL
			}

		case unicode.IsNumber(r) || r == '.':
			switch mode {
			case AWAIT:
				cursor.handleNew()
				word = string(r)
				mode = NUMBER
			case SYMBOL:
				cursor.implement(word)
				word = string(r)
				mode = NUMBER
			case NUMBER:
				word += string(r)
			}

		case r == '(':
			cursor.implement(word)
			mode = AWAIT

		case r == ',':
			cursor.close(word)
			cursor.nextArg()
			mode = AWAIT

		case r == ')':
			cursor.close(word)
			cursor.climb()
			mode = AWAIT

		case r == '+' || r == '-' || r == '*' || r == '/':
			cursor.close(word)
			cursor.pemdas(string(r))
			mode = AWAIT
		}

		//fmt.Println("Finished in mode", mode)
		//fmt.Println(cursor.getTree())
		//fmt.Println()
	}
	if mode != AWAIT {
		cursor.close(word)
	}

	for cursor.position.parent != nil {
		cursor.position = cursor.position.parent
	}
	return *cursor.position, nil
}
