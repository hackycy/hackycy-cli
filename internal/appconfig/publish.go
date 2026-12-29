package appconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func (store *Store) publishDocument(document document) (err error) {
	contents, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return fmt.Errorf("encode configuration: %w", err)
	}
	candidate, err := writePrivateCandidate(store.configDirectory, configFileName+".candidate-*", append(contents, '\n'))
	if err != nil {
		return fmt.Errorf("write configuration candidate: %w", err)
	}
	defer func() {
		if cleanupErr := os.Remove(candidate); cleanupErr != nil && !errors.Is(cleanupErr, os.ErrNotExist) && err == nil {
			err = fmt.Errorf("clean up configuration candidate: %w", cleanupErr)
		}
	}()

	if err := store.replaceConfigFile(candidate, store.configPath()); err != nil {
		return fmt.Errorf("replace configuration: %w", err)
	}
	return nil
}
