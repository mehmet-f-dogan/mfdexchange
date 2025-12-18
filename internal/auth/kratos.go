package auth

import (
	"context"
	"fmt"

	"github.com/mehmetfdogan/mfdexchange/internal/config"
	kclient "github.com/ory/kratos-client-go"
)

type kratos struct {
	PublicURL    string
	AdminURL     string
	PublicClient *kclient.APIClient
	AdminClient  *kclient.APIClient
}

func newKratos(cfg config.Service) *kratos {
	publicUrl, _ := cfg.GetOrDefault("KRATOS_PUBLIC", "http://localhost:4433")
	adminUrl, _ := cfg.GetOrDefault("KRATOS_ADMIN", "http://localhost:4434")
	return &kratos{
		PublicURL:    publicUrl,
		AdminURL:     adminUrl,
		PublicClient: createClient(publicUrl),
		AdminClient:  createClient(adminUrl),
	}
}

func createClient(url string) *kclient.APIClient {
	config := kclient.NewConfiguration()
	config.Servers = kclient.ServerConfigurations{
		{
			URL: url,
		},
	}
	return kclient.NewAPIClient(config)
}

func (k *kratos) ValidateSession(ctx context.Context, token string) (*User, error) {
	client := k.PublicClient

	session, _, err := client.FrontendAPI.ToSession(ctx).
		XSessionToken(token).
		Execute()

	if err != nil {
		return nil, fmt.Errorf("invalid session: %w", err)
	}

	user := &User{}
	user.ID = session.Identity.Id
	if traits, ok := session.Identity.Traits.(map[string]interface{}); ok {
		user.Traits = traits
		if email, ok := traits["email"].(string); ok {
			user.Email = email
		}
	}

	return user, nil
}

func (k *kratos) Login(ctx context.Context, email, password string) (string, error) {
	client := k.PublicClient

	flowResp, _, err := client.FrontendAPI.CreateNativeLoginFlow(ctx).Execute()
	if err != nil {
		return "", fmt.Errorf("failed to create login flow: %w", err)
	}

	updateBody := kclient.UpdateLoginFlowBody{
		UpdateLoginFlowWithPasswordMethod: &kclient.UpdateLoginFlowWithPasswordMethod{
			Method:     "password",
			Identifier: email,
			Password:   password,
		},
	}

	loginResp, _, err := client.FrontendAPI.UpdateLoginFlow(ctx).
		Flow(flowResp.Id).
		UpdateLoginFlowBody(updateBody).
		Execute()

	if err != nil {
		return "", fmt.Errorf("failed to update login flow: %w", err)
	}

	return *loginResp.SessionToken, nil
}

func (k *kratos) Register(ctx context.Context, email, password string) (*User, error) {
	client := k.PublicClient

	flowResp, _, err := client.FrontendAPI.CreateNativeRegistrationFlow(ctx).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to create registration flow: %w", err)
	}

	updateBody := kclient.UpdateRegistrationFlowBody{
		UpdateRegistrationFlowWithPasswordMethod: &kclient.UpdateRegistrationFlowWithPasswordMethod{
			Method:   "password",
			Password: password,
			Traits: map[string]interface{}{
				"email": email,
			},
		},
	}

	registrationResp, httpResp, err := client.FrontendAPI.UpdateRegistrationFlow(ctx).
		Flow(flowResp.Id).
		UpdateRegistrationFlowBody(updateBody).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("registration failed: %w", err)
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode > 299 {
		return nil, fmt.Errorf("registration failed with status: %d", httpResp.StatusCode)
	}

	user := &User{}
	user.ID = registrationResp.Identity.Id
	if traits, ok := registrationResp.Identity.Traits.(map[string]interface{}); ok {
		user.Traits = traits
		if email, ok := traits["email"].(string); ok {
			user.Email = email
		}
	}

	return user, nil
}

func (k *kratos) Logout(ctx context.Context, sessionToken string) error {
	client := k.PublicClient

	_, err := client.FrontendAPI.PerformNativeLogout(ctx).
		PerformNativeLogoutBody(kclient.PerformNativeLogoutBody{
			SessionToken: sessionToken,
		}).
		Execute()
	if err != nil {
		return fmt.Errorf("failed to logout: %w", err)
	}

	return nil
}
