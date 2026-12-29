//go:build !windows

package windowsacl

func EnsurePrivateDirectory(string) error {
	return nil
}

func VerifyPrivateDirectory(string) error {
	return nil
}

func RestrictPrivatePath(string) error {
	return nil
}

func VerifyPrivatePath(string) error {
	return nil
}
