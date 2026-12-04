package issuance

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/cloudevents/sdk-go/v2/event"
	cloudeventprovider "github.com/eclipse-xfsc/cloud-event-provider"
	"github.com/eclipse-xfsc/nats-message-library/common"
	"github.com/eclipse-xfsc/oid4-vci-issuer-dummycontentsigner/config"
	"github.com/eclipse-xfsc/oid4-vci-issuer-dummycontentsigner/metadata"
	"github.com/eclipse-xfsc/oid4-vci-issuer-dummycontentsigner/tenant"
	issuance "github.com/eclipse-xfsc/oid4-vci-issuer-service/pkg/messaging"
)

func signCredential(credential map[string]interface{}, tenantId, groupid, namespace, signerkey, url, origin, statusurl, nonce, format, group string) (any, error) {

	env := os.Getenv("DUMMYCONTENTSIGNER_STATUS")
	var err error
	status := false

	if env != "" {
		status, err = strconv.ParseBool(env)

		if err != nil {
			status = false
		}
	}

	credential["namespace"] = namespace
	credential["group"] = group
	credential["key"] = signerkey
	credential["status"] = status
	credential["nonce"] = nonce

	if format == "ldp_vc" {
		credential["statuslisttype"] = "BitstringStatusList"
	} else {
		credential["statuslisttype"] = "application/statuslist+jwt"
	}

	body, err := json.Marshal(credential)
	if err != nil {
		return nil, err
	}

	r, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	r.Header.Add("Content-Type", "application/json")
	r.Header.Add("x-origin", statusurl)
	r.Header.Add("x-tenantid", tenantId)
	r.Header.Add("x-groupid", groupid)

	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	res, err := client.Do(r)
	if err != nil || res.StatusCode != 200 {
		if res != nil && res.StatusCode != 200 {
			b, _ := io.ReadAll(res.Body)
			return nil, errors.New("signer service returned no 200: " + string(b))
		}
		return nil, err
	}

	defer res.Body.Close()

	b, err := io.ReadAll(res.Body)

	if format == "ldp_vc" {
		var post map[string]interface{}

		derr := json.NewDecoder(bytes.NewBuffer(b)).Decode(&post)

		if derr != nil {
			return nil, err
		}

		if post == nil {
			return nil, errors.New("no content could be signed")
		}

		return post, nil
	}

	return strings.Trim(strings.Replace(string(b), "\"", "", -1), "\n"), nil
}

func originToDIDWeb(origin string) (string, error) {

	u, err := url.Parse(origin)
	if err != nil {
		return "", err
	}
	if u.Hostname() == "" {
		return "", fmt.Errorf("invalid origin: %s", origin)
	}
	// A non-default HTTPS port is part of the did:web authority. Dropping it
	// makes a peer issuer advertise another instance's verification key.
	authority := u.Hostname()
	if u.Port() != "" {
		authority += "%3A" + u.Port()
	}
	return "did:web:" + authority, nil

}

func CredentialReply(conf config.Config, storage IssuanceStorage, registry *tenant.Registry) {

	client, err := cloudeventprovider.New(
		cloudeventprovider.Config{Protocol: cloudeventprovider.ProtocolTypeNats, Settings: conf.Nats},
		cloudeventprovider.ConnectionTypeRep,
		metadata.BaseRegistration.Issuer.CredentialConfigurationsSupported[metadata.CredentialIdentifier].Subject+".issue",
	)
	if err != nil {
		panic(err)
	}

	for {
		if err := client.ReplyCtx(context.Background(), func(ctx context.Context, event event.Event) (*event.Event, error) {
			log.Printf("Event received %+v", event)
			var req issuance.IssuanceModuleReq
			err := json.Unmarshal(event.DataEncoded, &req)

			if err != nil {
				return nil, err
			}

			reply := issuance.IssuanceModuleRep{
				Reply: common.Reply{
					TenantId:  req.TenantId,
					RequestId: req.RequestId,
					GroupId:   req.GroupId,
				},
				Format: req.Format,
			}

			cred, err := storage.GetCredential(req.Code)

			if err != nil || cred == nil {
				log.Printf("Error %+v", err)
				reply.Error = &common.Error{
					Id:     "no credential found",
					Status: 400,
					Msg:    err.Error(),
				}
			}

			cred["issuer"], err = originToDIDWeb(req.Origin)

			if req.Format == "" {
				reply.Format = cred["format"].(string)
			}

			if err != nil {
				log.Printf("Error %+v", err)
				reply.Error = &common.Error{
					Id:     "credential-load-error",
					Status: 400,
					Msg:    err.Error(),
				}
			} else {

				if req.Holder != "" {
					cred["holder"] = req.Holder
				}
				t, ok := registry.Get(req.TenantId)
				statusurl := req.Origin

				if ok {
					if t.StatusEndpoint != nil && *t.StatusEndpoint != "" {
						statusurl = *t.StatusEndpoint
					}

					if reply.Format == "dc+sd-jwt" {

						registration := metadata.BuildRegistration(t)
						configuration :=
							registration.Issuer.CredentialConfigurationsSupported[metadata.CredentialIdentifier2]
						if configuration.Vct != nil &&
							strings.TrimSpace(*configuration.Vct) != "" {
							vct := *configuration.Vct
							// Actual SD-JWT payload used by the signer
							if payload, ok := cred["credentialSubject"].(map[string]interface{}); ok {
								payload["vct"] = vct
							}
						}

					}
				}

				log.Printf(

					"credential before signing: format=%s vct=%v credential=%+v",
					reply.Format,
					cred["vct"],
					cred,
				)

				c, err := signCredential(cred, req.TenantId, req.GroupId, req.Namespace, req.SignerKey, conf.SignerCredentialUrl, req.Origin, statusurl, req.Code, reply.Format, req.Group)

				if err != nil {
					return nil, err
				}

				if c == nil {
					reply.Error = &common.Error{
						Id:     "credential-load-error",
						Status: 400,
						Msg:    err.Error(),
					}
				} else {
					reply.Credential = c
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
