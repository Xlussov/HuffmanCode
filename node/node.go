package node

type Node struct {
	Char  byte
	Freq  int
	Left  *Node
	Right *Node
}

func New(char byte, freq int) *Node {
	return &Node{
		Char:  char,
		Freq:  freq,
		Left:  nil,
		Right: nil,
	}
}
