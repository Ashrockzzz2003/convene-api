package logger

import "context"

type ctxKeyType string

var LoggerCtxFieldKey ctxKeyType = "logger.fields"

func AppendFieldsToContext(ctx context.Context, fields ...Field) context.Context {

	var existingLogFields []Field
	if f, ok := ctx.Value(LoggerCtxFieldKey).([]Field); ok {
		existingLogFields = f
	}

	// Merge the existing fields with new fields
	existingFieldsMap := make(map[string]Field)
	for _, existingField := range existingLogFields {
		existingFieldsMap[existingField.Key] = existingField
	}
	for _, incomingField := range fields {
		existingFieldsMap[incomingField.Key] = incomingField
	}

	var newLogFields []Field

	for _, newField := range existingFieldsMap {
		newLogFields = append(newLogFields, newField)
	}

	return context.WithValue(ctx, LoggerCtxFieldKey, newLogFields)
}

func GetFieldsFromContext(ctx context.Context, fields []Field) []Field {
	if ctxField, ok := ctx.Value(LoggerCtxFieldKey).([]Field); ok {
		fields = append(fields, ctxField...)
	}

	return fields
}
