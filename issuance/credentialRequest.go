package issuance

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/cloudevents/sdk-go/v2/event"
	cloudeventprovider "github.com/eclipse-xfsc/cloud-event-provider"
	messaging "github.com/eclipse-xfsc/nats-message-library"
	"github.com/eclipse-xfsc/nats-message-library/common"
	"github.com/eclipse-xfsc/oid4-vci-issuer-dummycontentsigner/config"
	"github.com/eclipse-xfsc/oid4-vci-issuer-dummycontentsigner/metadata"
	"github.com/eclipse-xfsc/oid4-vci-issuer-dummycontentsigner/tenant"
	issumsg "github.com/eclipse-xfsc/oid4-vci-issuer-service/pkg/messaging"
	"github.com/eclipse-xfsc/oid4-vci-vp-library/model/credential"
	"github.com/google/uuid"
)

func createCredential(code string, payload map[string]interface{}, storage IssuanceStorage, identifier string) error {
	credential, err := prepareCredential(payload, identifier, time.Now())
	if err != nil {
		return err
	}
	return storage.AddCredential(code, credential)
}

func CredentialRequest(conf config.Config, registry *tenant.Registry, storage IssuanceStorage) {

	authclient, _ := cloudeventprovider.New(
		cloudeventprovider.Config{Protocol: cloudeventprovider.ProtocolTypeNats, Settings: conf.Nats},
		cloudeventprovider.ConnectionTypeReq,
		issumsg.TopicOffering,
	)

	client, _ := cloudeventprovider.New(
		cloudeventprovider.Config{Protocol: cloudeventprovider.ProtocolTypeNats, Settings: conf.Nats},
		cloudeventprovider.ConnectionTypeRep,
		metadata.BaseRegistration.Issuer.CredentialConfigurationsSupported[metadata.CredentialIdentifier].Subject+".request",
	)

	for {
		if err := client.ReplyCtx(context.Background(), func(ctx context.Context, event event.Event) (*event.Event, error) {

			var req messaging.IssuanceRequest
			err := json.Unmarshal(event.DataEncoded, &req)

			if err != nil {
				return nil, err
			}

			_, ok := registry.Get(req.TenantId)

			if !ok {
				return nil, fmt.Errorf("cannot prepare credential, tenant %s not reqistered", req.TenantId)
			}
			// Validate the full issuance contract before allocating an offer/code.
			if _, err := prepareCredential(req.Payload, req.Identifier, time.Now()); err != nil {
				return nil, err
			}

			reply := messaging.IssuanceReply{
				Reply: common.Reply{
					TenantId:  req.TenantId,
					RequestId: req.RequestId,
					GroupId:   req.GroupId,
				},
			}

			nonce := uuid.NewString()
			offerReq := issumsg.OfferingURLReq{
				Request: common.Request{
					TenantId:  req.TenantId,
					RequestId: req.RequestId,
					GroupId:   reply.GroupId,
				},
				Params: issumsg.AuthorizationReq{
					CredentialConfigurations: []credential.CredentialConfigurationIdentifier{
						credential.CredentialConfigurationIdentifier{
							Id: req.Identifier,
						},
					},
					GrantType: "urn:ietf:params:oauth:grant-type:pre-authorized_code",
					TwoFactor: issumsg.TwoFactor{
						Enabled: false,
					},
					Nonce: nonce,
				},
			}

			r, _ := json.Marshal(offerReq)

			authevent, err := cloudeventprovider.NewEvent("test-issuer", issumsg.EventTypeOffering, r)

			if err != nil {
				reply.Error = &common.Error{
					Id:     "auth-req-error",
					Status: 400,
					Msg:    err.Error(),
				}
			}

			authrep, err := authclient.RequestCtx(ctx, authevent)

			if err != nil {
				reply.Error = &common.Error{
					Id:     "credential-req-error",
					Status: 400,
					Msg:    err.Error(),
				}
			}

			if authrep != nil {

				var resp issumsg.OfferingURLResp

				err = json.Unmarshal(authrep.Data(), &resp)

				if err == nil {
					err = createCredential(resp.Code, req.Payload, storage, req.Identifier)
				}

				if err != nil {
					reply.Error = &common.Error{
						Id:     "credential-req-error",
						Status: 400,
						Msg:    err.Error(),
					}
				} else {
					reply.Offer = resp.CredentialOffer
				}
			} else {
				reply.Error = &common.Error{
					Id:     "credential-req-error",
					Status: 400,
					Msg:    "no result",
				}
			}

			b, err := json.Marshal(reply)

			if err != nil {
				return nil, err
			}

			event, err = cloudeventprovider.NewEvent("test-issuer", "dummycontentsigner", b)
			if err != nil {
				return nil, err
			}

			return &event, nil
		}); err != nil {
			log.Printf("%+v", err)
			continue
		}
	}
}
