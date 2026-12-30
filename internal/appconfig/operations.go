package appconfig

import "sync"

type keysForWrite func() (configKeys, error)

// updateDocument serializes the complete read, optional key creation and publish.
func (store *Store) updateDocument(mutate func(*document, keysForWrite) error) (err error) {
	lock, err := store.acquireConfigLock()
	if err != nil {
		return err
	}
	defer func() {
		if releaseErr := lock.release(); releaseErr != nil && err == nil {
			err = releaseErr
		}
	}()
	doc, _, err := store.readDocument()
	if err != nil {
		return err
	}
	// Validate existing bindings even for deletions. An unbound document
	// only needs a key if this edit actually saves a credential.
	keys := sync.OnceValues(func() (configKeys, error) { return store.bindKeys(&doc) })
	if doc.requiresKey() {
		if _, err := keys(); err != nil {
			return err
		}
	}
	if err := mutate(&doc, keys); err != nil {
		return err
	}
	return store.publishDocument(doc)
}

func appendOrderedName(order []string, name string) []string {
	for _, existing := range order {
		if existing == name {
			return order
		}
	}
	return append(order, name)
}

func removeOrderedName(order []string, name string) []string {
	filtered := order[:0]
	for _, existing := range order {
		if existing != name {
			filtered = append(filtered, existing)
		}
	}
	return filtered
}
