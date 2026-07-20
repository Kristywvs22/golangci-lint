import (
    "golang.org/x/tools/go/buildutil"
)

func (c *Cache) Get(pkg *buildutil.Package) (*Result, bool) {
    key, err := generateCacheKey(pkg)
    if err!= nil {
        return nil, false
    }
    return c.cache.Get(key)
}

func (c *Cache) Set(pkg *buildutil.Package, result *Result) {
    key, err := generateCacheKey(pkg)
    if err!= nil {
        return
    }
    c.cache.Set(key, result)
}