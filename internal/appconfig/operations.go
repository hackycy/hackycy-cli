package appconfig

import "sync"

type keysForWrite func() (configKeys, error)

func (store *Store) updateDocument(mutate func(*document, keysForWrite) error) error {
	return store.editDocument(func(doc *document, _ bool) (bool, error) {
		// Validate existing bindings even for deletions. An unbound document
		// only needs a key if this edit actually saves a credential.
		keys := sync.OnceValues(func() (configKeys, error) { return store.bindKeys(doc) })
		if doc.requiresKey() {
			if _, err := keys(); err != nil {
				return false, err
			}
		}
		return true, mutate(doc, keys)
	})
}

// editDocument serializes the complete read, optional key creation and publish.
func (store *Store) editDocument(edit func(*document, bool) (bool, error)) (err error) {
	lock, err := store.acquireConfigLock()
	if err != nil {
		return err
	}
	defer func() {
		if releaseErr := lock.release(); releaseErr != nil && err == nil {
			err = releaseErr
		}
	}()
	doc, exists, err := store.readDocument()
	if err != nil {
		return err
	}
	publish, err := edit(&doc, exists)
	if err != nil || !publish {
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
