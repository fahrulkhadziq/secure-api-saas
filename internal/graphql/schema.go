package graphql

import (
	"secure-api-saas/internal/model"
	"secure-api-saas/internal/service"
	"time"

	"github.com/graphql-go/graphql"
)

func NewSchema(auth *service.AuthService, tenantService *service.TenantService) (graphql.Schema, error) {
	userType := graphql.NewObject(graphql.ObjectConfig{
		Name: "User",
		Fields: graphql.Fields{
			"id":        &graphql.Field{Type: graphql.ID},
			"email":     &graphql.Field{Type: graphql.String},
			"name":      &graphql.Field{Type: graphql.String},
			"tenant_id": &graphql.Field{Type: graphql.Int},
		},
	})

	tenantType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Tenant",
		Fields: graphql.Fields{
			"id":   &graphql.Field{Type: graphql.ID},
			"name": &graphql.Field{Type: graphql.String},
		},
	})

	planType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Plan",
		Fields: graphql.Fields{
			"id":          &graphql.Field{Type: graphql.ID},
			"name":        &graphql.Field{Type: graphql.String},
			"description": &graphql.Field{Type: graphql.String},
			"price_cents": &graphql.Field{Type: graphql.Int},
		},
	})

	subscriptionType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Subscription",
		Fields: graphql.Fields{
			"id":        &graphql.Field{Type: graphql.ID},
			"tenant_id": &graphql.Field{Type: graphql.Int},
			"plan_id":   &graphql.Field{Type: graphql.Int},
			"status":    &graphql.Field{Type: graphql.String},
			"valid_until": &graphql.Field{
				Type: graphql.String,
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					if sub, ok := p.Source.(*model.Subscription); ok {
						return sub.ValidUntil.Format(time.RFC3339), nil
					}
					return nil, nil
				},
			},
		},
	})

	rootQuery := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"me": &graphql.Field{
				Type: userType,
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					actor, ok := p.Context.Value("actor").(*model.User)
					if !ok || actor == nil {
						return nil, service.ErrInvalidToken
					}
					return actor, nil
				},
			},
			"my_tenant": &graphql.Field{
				Type: tenantType,
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					actor, ok := p.Context.Value("actor").(*model.User)
					if !ok || actor == nil || actor.TenantID == 0 {
						return nil, service.ErrInvalidToken
					}
					return tenantService.GetTenantByID(actor.TenantID)
				},
			},
			"my_subscription": &graphql.Field{
				Type: subscriptionType,
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					actor, ok := p.Context.Value("actor").(*model.User)
					if !ok || actor == nil || actor.TenantID == 0 {
						return nil, service.ErrInvalidToken
					}
					return tenantService.GetActiveSubscription(actor.TenantID)
				},
			},
		},
	})

	loginType := graphql.NewObject(graphql.ObjectConfig{
		Name: "LoginResult",
		Fields: graphql.Fields{
			"access_token":  &graphql.Field{Type: graphql.String},
			"refresh_token": &graphql.Field{Type: graphql.String},
		},
	})

	rootMutation := graphql.NewObject(graphql.ObjectConfig{
		Name: "Mutation",
		Fields: graphql.Fields{
			"register": &graphql.Field{
				Type: userType,
				Args: graphql.FieldConfigArgument{
					"email":    &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
					"name":     &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
					"password": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					email := p.Args["email"].(string)
					name := p.Args["name"].(string)
					password := p.Args["password"].(string)
					return auth.Register(p.Context, email, name, password)
				},
			},
			"login": &graphql.Field{
				Type: loginType,
				Args: graphql.FieldConfigArgument{
					"email":    &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
					"password": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					email := p.Args["email"].(string)
					password := p.Args["password"].(string)
					result, err := auth.Login(p.Context, email, password)
					if err != nil {
						return nil, err
					}
					return map[string]interface{}{"access_token": result.AccessToken, "refresh_token": result.RefreshToken}, nil
				},
			},
			"createTenant": &graphql.Field{
				Type: tenantType,
				Args: graphql.FieldConfigArgument{
					"name": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					name := p.Args["name"].(string)
					return tenantService.CreateTenant(p.Context, name)
				},
			},
			"createPlan": &graphql.Field{
				Type: planType,
				Args: graphql.FieldConfigArgument{
					"name":        &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
					"description": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
					"price_cents": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					name := p.Args["name"].(string)
					description := p.Args["description"].(string)
					price := p.Args["price_cents"].(int)
					return tenantService.CreatePlan(p.Context, name, description, price)
				},
			},
			"subscribeTenant": &graphql.Field{
				Type: subscriptionType,
				Args: graphql.FieldConfigArgument{
					"plan_id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					actor, ok := p.Context.Value("actor").(*model.User)
					if !ok || actor == nil || actor.TenantID == 0 {
						return nil, service.ErrInvalidToken
					}
					planID := uint(p.Args["plan_id"].(int))
					return tenantService.SubscribeTenant(p.Context, actor.TenantID, planID)
				},
			},
		},
	})

	return graphql.NewSchema(graphql.SchemaConfig{Query: rootQuery, Mutation: rootMutation})
}
