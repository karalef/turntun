package telemost

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/karalef/turntun/common"
	"github.com/karalef/turntun/turn"
	"github.com/karalef/turntun/turn/debug"
)

type PartMeta struct {
	Name        string `json:"name"`
	Role        string `json:"role"`
	Description string `json:"description"`
	SendAudio   bool   `json:"sendAudio"`
	SendVideo   bool   `json:"sendVideo"`
}

type PartAttrs struct {
	Name        string `json:"name"`
	Role        string `json:"role"`
	Description string `json:"description"`
}

type SdkInfo struct {
	Implementation string `json:"implementation"`
	Version        string `json:"version"`
	UserAgent      string `json:"userAgent"`
	HwConcurrency  int    `json:"hwConcurrency"`
}

type Capabilities struct {
	OfferAnswerMode             []string `json:"offerAnswerMode"`
	InitialSubscriberOffer      []string `json:"initialSubscriberOffer"`
	SlotsMode                   []string `json:"slotsMode"`
	SimulcastMode               []string `json:"simulcastMode"`
	SelfVadStatus               []string `json:"selfVadStatus"`
	DataChannelSharing          []string `json:"dataChannelSharing"`
	VideoEncoderConfig          []string `json:"videoEncoderConfig"`
	DataChannelVideoCodec       []string `json:"dataChannelVideoCodec"`
	BandwidthLimitationReason   []string `json:"bandwidthLimitationReason"`
	SdkDefaultDeviceManagement  []string `json:"sdkDefaultDeviceManagement"`
	JoinOrderLayout             []string `json:"joinOrderLayout"`
	PinLayout                   []string `json:"pinLayout"`
	SendSelfViewVideoSlot       []string `json:"sendSelfViewVideoSlot"`
	ServerLayoutTransition      []string `json:"serverLayoutTransition"`
	SdkPublisherOptimizeBitrate []string `json:"sdkPublisherOptimizeBitrate"`
	SdkNetworkLostDetection     []string `json:"sdkNetworkLostDetection"`
	SdkNetworkPathMonitor       []string `json:"sdkNetworkPathMonitor"`
	PublisherVp9                []string `json:"publisherVp9"`
	SvcMode                     []string `json:"svcMode"`
	SubscriberOfferAsyncAck     []string `json:"subscriberOfferAsyncAck"`
	SvcModes                    []string `json:"svcModes"`
	ReportTelemetryModes        []string `json:"reportTelemetryModes"`
	KeepDefaultDevicesModes     []string `json:"keepDefaultDevicesModes"`
}

type HelloPayload struct {
	ParticipantMeta        PartMeta     `json:"participantMeta"`
	ParticipantAttributes  PartAttrs    `json:"participantAttributes"`
	SendAudio              bool         `json:"sendAudio"`
	SendVideo              bool         `json:"sendVideo"`
	SendSharing            bool         `json:"sendSharing"`
	ParticipantID          string       `json:"participantId"`
	RoomID                 string       `json:"roomId"`
	ServiceName            string       `json:"serviceName"`
	Credentials            string       `json:"credentials"`
	CapabilitiesOffer      Capabilities `json:"capabilitiesOffer"`
	SdkInfo                SdkInfo      `json:"sdkInfo"`
	SdkInitializationID    string       `json:"sdkInitializationId"`
	DisablePublisher       bool         `json:"disablePublisher"`
	DisableSubscriber      bool         `json:"disableSubscriber"`
	DisableSubscriberAudio bool         `json:"disableSubscriberAudio"`
}

type HelloRequest struct {
	UID   string       `json:"uid"`
	Hello HelloPayload `json:"hello"`
}

type HelloResponse struct {
	UID         string `json:"uid"`
	ServerHello struct {
		RtcConfiguration struct {
			IceServers []struct {
				Urls       []string `json:"urls"`
				Username   string   `json:"username"`
				Credential string   `json:"credential"`
			} `json:"iceServers"`
		} `json:"rtcConfiguration"`
	} `json:"serverHello"`
}

type Ack struct {
	UID string `json:"uid"`
	Ack struct {
		Status struct {
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"status"`
	} `json:"ack"`
}

func GetCreds(ctx context.Context, link string) (*turn.Creds, error) {
	conf, err := getConference(ctx, link)
	if err != nil {
		return nil, err
	}

	conn, err := wsDial(ctx, conf.ClientConfiguration.MediaServerURL)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	trace := debug.TraceFromContext(ctx)

	hello := HelloRequest{
		UID: uuid.New().String(),
		Hello: HelloPayload{
			ParticipantMeta: PartMeta{
				Name:        "ttun",
				Role:        "SPEAKER",
				Description: "",
				SendAudio:   false,
				SendVideo:   false,
			},
			ParticipantAttributes: PartAttrs{
				Name:        "ttun",
				Role:        "SPEAKER",
				Description: "",
			},
			SendAudio:   false,
			SendVideo:   false,
			SendSharing: false,

			ParticipantID: conf.PeerID,
			RoomID:        conf.RoomID,
			ServiceName:   "telemost",
			Credentials:   conf.Credentials,
			SdkInfo: SdkInfo{
				Implementation: "browser",
				Version:        "5.15.0",
				UserAgent:      userAgent,
				HwConcurrency:  4,
			},
			SdkInitializationID:    uuid.New().String(),
			DisablePublisher:       false,
			DisableSubscriber:      false,
			DisableSubscriberAudio: false,
			CapabilitiesOffer: Capabilities{
				OfferAnswerMode:             []string{"SEPARATE"},
				InitialSubscriberOffer:      []string{"ON_HELLO"},
				SlotsMode:                   []string{"FROM_CONTROLLER"},
				SimulcastMode:               []string{"DISABLED"},
				SelfVadStatus:               []string{"FROM_SERVER"},
				DataChannelSharing:          []string{"TO_RTP"},
				VideoEncoderConfig:          []string{"NO_CONFIG"},
				DataChannelVideoCodec:       []string{"VP8"},
				BandwidthLimitationReason:   []string{"BANDWIDTH_REASON_DISABLED"},
				SdkDefaultDeviceManagement:  []string{"SDK_DEFAULT_DEVICE_MANAGEMENT_DISABLED"},
				JoinOrderLayout:             []string{"JOIN_ORDER_LAYOUT_DISABLED"},
				PinLayout:                   []string{"PIN_LAYOUT_DISABLED"},
				SendSelfViewVideoSlot:       []string{"SEND_SELF_VIEW_VIDEO_SLOT_DISABLED"},
				ServerLayoutTransition:      []string{"SERVER_LAYOUT_TRANSITION_DISABLED"},
				SdkPublisherOptimizeBitrate: []string{"SDK_PUBLISHER_OPTIMIZE_BITRATE_DISABLED"},
				SdkNetworkLostDetection:     []string{"SDK_NETWORK_LOST_DETECTION_DISABLED"},
				SdkNetworkPathMonitor:       []string{"SDK_NETWORK_PATH_MONITOR_DISABLED"},
				PublisherVp9:                []string{"PUBLISH_VP9_DISABLED"},
				SvcMode:                     []string{"SVC_MODE_DISABLED"},
				SubscriberOfferAsyncAck:     []string{"SUBSCRIBER_OFFER_ASYNC_ACK_DISABLED"},
				SvcModes:                    []string{"FALSE"},
				ReportTelemetryModes:        []string{"TRUE"},
				KeepDefaultDevicesModes:     []string{"TRUE"},
			},
		},
	}

	if err = conn.WriteJSON(hello); err != nil {
		return nil, fmt.Errorf("ws write: %w", err)
	}
	if err = trace.WSWrite(hello); err != nil {
		return nil, err
	}

	conn.SetReadDeadline(time.Now().Add(15 * time.Second))

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return nil, fmt.Errorf("ws read: %w", err)
		}
		if err = trace.WSRead(msg); err != nil {
			return nil, err
		}

		ack, err := common.UnmarshalJSON[Ack](msg)
		if err == nil {
			switch ack.Ack.Status.Code {
			case "OK":
				continue
			case "":
			default:
				return nil, fmt.Errorf("ack: %s: %s", ack.Ack.Status.Code, ack.Ack.Status.Description)
			}
		}

		resp, err := common.UnmarshalJSON[HelloResponse](msg)
		if err != nil {
			continue
		}

		for _, s := range resp.ServerHello.RtcConfiguration.IceServers {
			for _, u := range s.Urls {
				if !common.StartsWith(u, "turn:", "turns:") {
					continue
				}
				if strings.Contains(u, "transport=tcp") {
					continue
				}

				return &turn.Creds{
					Addr:       turn.CleanAddr(u),
					Username:   s.Username,
					Credential: s.Credential,
				}, nil
			}
		}
	}
}
