package telephony

import "fmt"

type Provider interface {
	BuildVoiceResponse(message string) (string, error)
	BuildGatherResponse(prompt string) (string, error)
}

type TwilioProvider struct{}

func NewTwilioProvider() *TwilioProvider {
	return &TwilioProvider{}
}

func (t *TwilioProvider) BuildVoiceResponse(message string) (string, error) {
	xml := fmt.Sprintf(`
<Response>
    <Say>%s</Say>
</Response>`, message)

	return xml, nil
}

func (t *TwilioProvider) BuildGatherResponse(prompt string) (string, error) {
	xml := fmt.Sprintf(`
<Response>
    <Gather input="speech" action="/webhook/voice" method="POST">
        <Say>%s</Say>
    </Gather>
</Response>`, prompt)

	return xml, nil
}
