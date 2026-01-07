package models

//--------------------------------------------------------------------------------------|

func OrganizeComments(comments []Comment, maxDepth int) []Comment {
	commentMap := make(map[int]*Comment)
	for i := range comments {
		commentMap[comments[i].ID] = &comments[i]
		comments[i].MaxDepth = maxDepth
		comments[i].Children = []*Comment{}
	}

	var rootComments []*Comment
	for i := range comments {
		c := &comments[i]
		if c.ParentID == nil {
			rootComments = append(rootComments, c)
			continue
		}

		parentID := *c.ParentID
		parent, exists := commentMap[parentID]
		if !exists {
			rootComments = append(rootComments, c)
			continue
		}

		parent.Children = append(parent.Children, c)
	}

	out := make([]Comment, len(rootComments))
	for i, c := range rootComments {
		out[i] = *c
	}
	return out
}
