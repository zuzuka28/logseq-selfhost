package profile

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Push atomically stores documents, journal entries and replay acknowledgements.
func (r *Repository) Push(
	ctx context.Context,
	cmd modelprofile.PushRepositoryCommand,
) (*modelprofile.PushResponse, error) {
	var response *modelprofile.PushResponse

	err := r.transaction(ctx, func(transaction *sql.Tx) error {
		result, applyErr := applyOperations(ctx, transaction, cmd.Operations)
		response = result

		return applyErr
	})
	if err != nil {
		return nil, err
	}

	return response, nil
}

func applyOperations(
	ctx context.Context,
	transaction *sql.Tx,
	operations []modelprofile.Operation,
) (*modelprofile.PushResponse, error) {
	response := &modelprofile.PushResponse{Results: make([]modelprofile.OperationResult, 0, len(operations))}
	for _, operation := range operations {
		result, err := pushOperation(ctx, transaction, operation)
		if err != nil {
			return nil, err
		}

		response.Results = append(response.Results, *result)
	}

	return response, nil
}

func pushOperation(
	ctx context.Context,
	transaction *sql.Tx,
	operation modelprofile.Operation,
) (*modelprofile.OperationResult, error) {
	fingerprint, err := fingerprintOperation(operation)
	if err != nil {
		return nil, err
	}

	previous, err := fetchAcknowledgement(ctx, transaction, operation.ID, fingerprint)
	if err != nil && !errors.Is(err, modelprofile.ErrNotFound) {
		return nil, err
	}

	if previous != nil {
		return previous, nil
	}

	result, err := applyOperation(ctx, transaction, operation)
	if err != nil {
		return nil, err
	}

	err = saveAcknowledgement(ctx, transaction, fingerprint, result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func fingerprintOperation(operation modelprofile.Operation) (string, error) {
	record := operationRecord{
		ID: operation.ID, Category: operation.Category, Key: operation.Key,
		BaseRevision: operation.BaseRevision, Data: operation.Data, Deleted: operation.Deleted,
	}

	payload, err := json.Marshal(record)
	if err != nil {
		return "", fmt.Errorf("encode profile operation: %w", err)
	}

	return digest(string(payload)), nil
}

func fetchAcknowledgement(
	ctx context.Context,
	transaction *sql.Tx,
	id, fingerprint string,
) (*modelprofile.OperationResult, error) {
	var (
		previous string
		encoded  []byte
	)

	err := transaction.QueryRowContext(ctx, "SELECT fingerprint,result FROM operations WHERE id=?", id).
		Scan(&previous, &encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, modelprofile.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("read profile operation: %w", err)
	}

	if fingerprint != previous {
		return nil, modelprofile.ErrInvalid
	}

	return decodeAcknowledgement(encoded)
}

func decodeAcknowledgement(encoded []byte) (*modelprofile.OperationResult, error) {
	var record resultRecord

	err := json.Unmarshal(encoded, &record)
	if err != nil {
		return nil, fmt.Errorf("decode profile acknowledgement: %w", err)
	}

	return &modelprofile.OperationResult{
		ID: record.ID, Conflict: record.Conflict,
		Change: modelprofile.Change{
			Revision: record.Change.Revision, Category: record.Change.Category, Key: record.Change.Key,
			Data: record.Change.Data, Deleted: record.Change.Deleted,
		},
	}, nil
}

func applyOperation(
	ctx context.Context,
	transaction *sql.Tx,
	operation modelprofile.Operation,
) (*modelprofile.OperationResult, error) {
	change, err := current(ctx, transaction, operation.Category, operation.Key)
	if err != nil {
		return nil, err
	}

	if change.Revision != operation.BaseRevision {
		return &modelprofile.OperationResult{ID: operation.ID, Conflict: true, Change: change}, nil
	}

	replacement, err := replace(ctx, transaction, modelprofile.Change{
		Category: operation.Category, Key: operation.Key, Data: operation.Data,
		Deleted: operation.Deleted, Revision: 0,
	})
	if err != nil {
		return nil, err
	}

	return &modelprofile.OperationResult{ID: operation.ID, Conflict: false, Change: replacement}, nil
}

func saveAcknowledgement(
	ctx context.Context,
	transaction *sql.Tx,
	fingerprint string,
	result *modelprofile.OperationResult,
) error {
	record := resultRecord{
		ID: result.ID, Conflict: result.Conflict,
		Change: changeRecord{
			Revision: result.Change.Revision, Category: result.Change.Category, Key: result.Change.Key,
			Data: result.Change.Data, Deleted: result.Change.Deleted,
		},
	}

	encoded, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("encode profile acknowledgement: %w", err)
	}

	_, err = transaction.ExecContext(ctx,
		"INSERT INTO operations(id,fingerprint,result) VALUES(?,?,?)", result.ID, fingerprint, encoded)
	if err != nil {
		return fmt.Errorf("record profile operation: %w", err)
	}

	return nil
}
