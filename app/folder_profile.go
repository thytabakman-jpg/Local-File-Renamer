package main

import "localrenamer/internal/semantic"

// The app owns admission, review and authorization. Pure scoring has no access
// to application state, the model process or the filesystem.
type semanticMember = semantic.Member
type semanticFolderScore = semantic.FolderScore

func rankSemanticFolders(query semanticMember, members []semanticMember) []semanticFolderScore {
	return semantic.RankFolders(query, members)
}
