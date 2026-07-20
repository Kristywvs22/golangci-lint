import (
    "bytes"
    "crypto/sha256"
    "encoding/hex"
    "io/ioutil"
    "os"
    "path/filepath"
    "strings"

    "golang.org/x/tools/go/buildutil"
)

func generateCacheKey(pkg *buildutil.Package) (string, error) {
    var buffer bytes.Buffer

    // Add package source files to the buffer
    for _, file := range pkg.GoFiles {
        content, err := ioutil.ReadFile(file)
        if err!= nil {
            return "", err
        }
        buffer.Write(content)
    }

    // Add workspace dependency source files to the buffer
    for _, depPkg := range pkg.Imports {
        if isLocalWorkspaceDependency(depPkg) {
            for _, file := range depPkg.GoFiles {
                content, err := ioutil.ReadFile(file)
                if err!= nil {
                    return "", err
                }
                buffer.Write(content)
            }
        }
    }

    // Compute the SHA256 hash of the buffer
    hash := sha256.New()
    hash.Write(buffer.Bytes())
    return hex.EncodeToString(hash.Sum(nil)), nil
}

func isLocalWorkspaceDependency(pkg *buildutil.Package) bool {
    // Check if the package is a local workspace dependency
    // This can be done by checking if the package's import path is within the workspace
    workspaceRoot, _ := os.Getwd()
    return strings.HasPrefix(pkg.Dir, workspaceRoot)
}