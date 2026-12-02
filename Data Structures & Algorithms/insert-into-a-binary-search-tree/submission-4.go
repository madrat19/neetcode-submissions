/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func insertIntoBST(root *TreeNode, val int) *TreeNode {
	node := root
	insertNode := &TreeNode {
		Val : val,
	}
	if node == nil {
		return insertNode
	}
    for {
		if val < node.Val {
			if node.Left != nil {
				node = node.Left
			} else {
				node.Left = insertNode
				break
			}
		}
		if val > node.Val{
			if node.Right != nil {
				node = node.Right
			} else {
				node.Right = insertNode
				break			
			}
		}
	}
	return root
}
