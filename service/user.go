package service

import (
	"context"
	"prometheus/dao"
	"prometheus/types"
	"prometheus/utils"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/log"
)

func CreateUser(ctx context.Context, user types.User) error {
	// New child span
	ctx, span := otel.Tracer("").Start(ctx, "service layer")
	defer span.End()

	// SetAttributes
	utils.AddAttributeNonPrimitive(&span, []types.OtelAttribues{{
		Key:   "data",
		Value: user,
	}})

	utils.AddAttributePrimitive(&span, []types.OtelAttribuesPrimitive{{
		Key:   "string key",
		Value: "string value",
	}, {
		Key:   "string key2",
		Value: "string value2",
	}})

	// AddEvent
	utils.CreateEvents(&span, "before inserting", "db query", "start executing")

	// span status
	span.SetStatus(codes.Ok, "")

	return dao.CreateUser(ctx, user)
}

func GetUsers(ctx context.Context) ([]types.User, error) {
	// New child span
	ctx, span := otel.Tracer("").Start(ctx, "service layer")
	defer span.End()

	// logging
	utils.Loggin(ctx, "body", "get all user successfully", log.SeverityInfo, "get user", "successfully")

	return dao.GetUsers(ctx)
}
