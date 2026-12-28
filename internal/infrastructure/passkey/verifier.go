// Package passkey implements the WebAuthn ceremonies behind passkeys.
package passkey

import (
	"encoding/json"
	"fmt"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
)

// Verifier implements domain.PasskeyVerifier.
type Verifier struct {
	webAuthn *webauthn.WebAuthn
}

// NewVerifier creates a Verifier for passkeys bound to the domain of the given web origin.
// Every ceremony requires the device to verify the person, by biometrics or PIN.
func NewVerifier(origin, domainName, displayName string) (*Verifier, error) {
	requireResidentKey := true
	webAuthn, err := webauthn.New(&webauthn.Config{
		RPID:                  domainName,
		RPDisplayName:         displayName,
		RPOrigins:             []string{origin},
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			RequireResidentKey: &requireResidentKey,
			UserVerification:   protocol.VerificationRequired,
		},
		// Some clients return outputs that nobody requested, such as credProps on Windows. None is used.
		ExtensionsUnsolicitedOutputPolicy: protocol.UnsolicitedOutputPolicyIgnore,
	})
	if err != nil {
		return nil, fmt.Errorf("configure passkeys: %w", err)
	}
	return &Verifier{webAuthn: webAuthn}, nil
}

// owner adapts a domain user to webauthn.User.
type owner struct {
	user        *domain.User
	credentials []webauthn.Credential
}

func newOwner(user *domain.User, passkeys []domain.Passkey) (*owner, error) {
	credentials := make([]webauthn.Credential, len(passkeys))
	for i, passkey := range passkeys {
		if err := json.Unmarshal(passkey.Record, &credentials[i]); err != nil {
			return nil, fmt.Errorf("decode passkey %s: %w", passkey.ID, err)
		}
	}
	return &owner{user: user, credentials: credentials}, nil
}

// WebAuthnID is the random user ID: it must not contain personal data.
func (o *owner) WebAuthnID() []byte                         { return []byte(o.user.ID) }
func (o *owner) WebAuthnName() string                       { return o.user.Username }
func (o *owner) WebAuthnDisplayName() string                { return o.user.Name + " " + o.user.LastName }
func (o *owner) WebAuthnCredentials() []webauthn.Credential { return o.credentials }

func (o *owner) descriptors() []protocol.CredentialDescriptor {
	descriptors := make([]protocol.CredentialDescriptor, len(o.credentials))
	for i := range o.credentials {
		descriptors[i] = o.credentials[i].Descriptor()
	}
	return descriptors
}

// encode returns the options for the browser and the session for the server.
func encode(options any, session *webauthn.SessionData) (json.RawMessage, []byte, error) {
	encodedOptions, err := json.Marshal(options)
	if err != nil {
		return nil, nil, fmt.Errorf("encode passkey options: %w", err)
	}
	encodedSession, err := json.Marshal(session)
	if err != nil {
		return nil, nil, fmt.Errorf("encode passkey session: %w", err)
	}
	return encodedOptions, encodedSession, nil
}

func decodeSession(session []byte) (webauthn.SessionData, error) {
	var data webauthn.SessionData
	if err := json.Unmarshal(session, &data); err != nil {
		return data, fmt.Errorf("decode passkey session: %w", err)
	}
	return data, nil
}

// invalid keeps the reason for the logs. The library puts it in a separate field.
func invalid(err error) error {
	if protocolErr, ok := err.(*protocol.Error); ok {
		return fmt.Errorf("%w: %s: %s", domain.ErrInvalidPasskey, protocolErr.Details, protocolErr.DevInfo)
	}
	return fmt.Errorf("%w: %w", domain.ErrInvalidPasskey, err)
}

// BeginRegistration starts the creation of a passkey on a device that has none of the existing ones.
func (v *Verifier) BeginRegistration(user *domain.User, existing []domain.Passkey) (json.RawMessage, []byte, error) {
	o, err := newOwner(user, existing)
	if err != nil {
		return nil, nil, err
	}
	creation, session, err := v.webAuthn.BeginRegistration(o, webauthn.WithExclusions(o.descriptors()))
	if err != nil {
		return nil, nil, fmt.Errorf("begin passkey registration: %w", err)
	}
	return encode(creation.Response, session)
}

// FinishRegistration verifies the response of the device and returns the new passkey, without a name.
func (v *Verifier) FinishRegistration(user *domain.User, existing []domain.Passkey, session, response []byte) (*domain.Passkey, error) {
	data, err := decodeSession(session)
	if err != nil {
		return nil, err
	}
	o, err := newOwner(user, existing)
	if err != nil {
		return nil, err
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(response)
	if err != nil {
		return nil, invalid(err)
	}
	credential, err := v.webAuthn.CreateCredential(o, data, parsed)
	if err != nil {
		return nil, invalid(err)
	}
	record, err := json.Marshal(credential)
	if err != nil {
		return nil, fmt.Errorf("encode passkey: %w", err)
	}
	return &domain.Passkey{UserID: user.ID, CredentialID: credential.ID, Record: record}, nil
}

// BeginLogin starts a login with any passkey, or with one of the user if it is not nil.
func (v *Verifier) BeginLogin(user *domain.User, passkeys []domain.Passkey) (json.RawMessage, []byte, error) {
	if user == nil {
		assertion, session, err := v.webAuthn.BeginDiscoverableLogin()
		if err != nil {
			return nil, nil, fmt.Errorf("begin passkey login: %w", err)
		}
		return encode(assertion.Response, session)
	}

	o, err := newOwner(user, passkeys)
	if err != nil {
		return nil, nil, err
	}
	assertion, session, err := v.webAuthn.BeginLogin(o)
	if err != nil {
		return nil, nil, fmt.Errorf("begin passkey login: %w", err)
	}
	return encode(assertion.Response, session)
}

// FinishLogin verifies the response of the device and returns whose passkey signed it.
func (v *Verifier) FinishLogin(session, response []byte, load domain.PasskeyOwner) (*domain.VerifiedLogin, error) {
	data, err := decodeSession(session)
	if err != nil {
		return nil, err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(response)
	if err != nil {
		return nil, invalid(err)
	}

	userID := string(data.UserID)
	if userID == "" {
		userID = string(parsed.Response.UserHandle)
		if err := uuid.Validate(userID); err != nil {
			return nil, invalid(fmt.Errorf("user handle: %w", err))
		}
	}
	user, passkeys, err := load(userID)
	if err != nil {
		return nil, err
	}
	o, err := newOwner(user, passkeys)
	if err != nil {
		return nil, err
	}

	var credential *webauthn.Credential
	if len(data.UserID) > 0 {
		credential, err = v.webAuthn.ValidateLogin(o, data, parsed)
	} else {
		sameOwner := func(_, _ []byte) (webauthn.User, error) { return o, nil }
		_, credential, err = v.webAuthn.ValidatePasskeyLogin(sameOwner, data, parsed)
	}
	if err != nil {
		return nil, invalid(err)
	}
	if credential.Authenticator.CloneWarning {
		return nil, fmt.Errorf("%w: the signature counter went back, so the passkey may be cloned", domain.ErrInvalidPasskey)
	}

	record, err := json.Marshal(credential)
	if err != nil {
		return nil, fmt.Errorf("encode passkey: %w", err)
	}
	return &domain.VerifiedLogin{UserID: user.ID, CredentialID: credential.ID, Record: record}, nil
}
