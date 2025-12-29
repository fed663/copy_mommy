package copy

type Parent struct {
	Name     string
	Children []Child
}

type Child struct {
	Name string
	Age  int
}

func CopyParent(mommy *Parent) Parent {
	if mommy == nil {
		return Parent{}
	}

	childCopy := make([]Child, len(mommy.Children))
	copy(childCopy, mommy.Children)
	return Parent{Name: mommy.Name, Children: childCopy}
}
