/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isValidBST(root *TreeNode) bool {
	ans := true
    var dfs func(root *TreeNode, mi, ma int)
	dfs = func(root *TreeNode, mi, ma int) {
		if root == nil {
			 return
		}
		if root.Val <= mi || root.Val >= ma {
			ans = false
			return
		}
		dfs(root.Left, mi, root.Val)
		dfs(root.Right, root.Val, ma)
	}
	dfs(root, -1000000001, 1000000001)
	return ans
}


