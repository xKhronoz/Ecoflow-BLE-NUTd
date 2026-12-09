package ecoflow

import (
	"testing"

	"github.com/xkhronoz/ecoflow-ble-nutd/internal/config"
	"github.com/xkhronoz/ecoflow-ble-nutd/internal/ecoflow/pb/pd335pb"
	"google.golang.org/protobuf/proto"
)

func TestAdditionalDeltaProfilesPublishBasicTelemetry(t *testing.T) {
	cases := []struct {
		prefix  string
		profile ProfileKind
		version byte
	}{
		{"P321", ProfileDelta3, 0x13},
		{"P322", ProfileDelta3, 0x13},
		{"D751", ProfileDelta3, 0x13},
		{"D511", ProfileDelta3, 0x13},
		{"R701", ProfileDelta2, 0x02},
		{"D365", ProfileDelta2, 0x02},
	}
	for _, tc := range cases {
		t.Run(tc.prefix, func(t *testing.T) {
			// This is a synthetic advertisement and packet, not a hardware trace.
			desc, err := resolveDescriptor(makeDiscovery("00:11:22:33:44:55", tc.prefix+"123456789012", 0))
			if err != nil {
				t.Fatal(err)
			}
			if desc.Profile != tc.profile || desc.PacketVersion != tc.version || !desc.XORPayload ||
				desc.SupportsTime != (tc.profile == ProfileDelta3) {
				t.Fatalf("unexpected descriptor: %+v", desc)
			}
			var packet Packet
			switch tc.profile {
			case ProfileDelta2:
				packet = Packet{Src: 0x02, CmdSet: 0x20, CmdID: 0x02, Payload: mustBinary(v2PDPrefix{
					SOC: 76, WattsInSum: 150, WattsOutSum: 94,
				})}
			case ProfileDelta3:
				payload, err := proto.Marshal(&pd335pb.DisplayPropertyUpload{
					CmsBattSoc: proto.Float32(76), PowInSumW: proto.Float32(150),
					PowOutSumW: proto.Float32(94), PlugInInfoAcChargerFlag: proto.Bool(true),
				})
				if err != nil {
					t.Fatal(err)
				}
				packet = Packet{Src: 0x02, CmdSet: 0xFE, CmdID: cmdIDDisplayProperty, Payload: payload}
			}
			telemetry, _, handled, err := newHandler(desc.Profile).HandlePacket(packet)
			if err != nil || !handled || telemetry == nil {
				t.Fatalf("HandlePacket: handled=%v, telemetry=%v, err=%v", handled, telemetry, err)
			}
			vars := liveVars(config.Device{}, desc, *telemetry, false)
			if vars["battery.charge"] != "76" || vars["ups.realpower"] != "94" {
				t.Fatalf("battery.charge=%q, ups.realpower=%q", vars["battery.charge"], vars["ups.realpower"])
			}
		})
	}
}

func TestNearbyUnsupportedDeltaPrefixesStayUnrecognised(t *testing.T) {
	for _, prefix := range []string{"P329", "D369", "P101", "R511"} {
		t.Run(prefix, func(t *testing.T) {
			if _, err := lookupProfile(prefix + "123456789012"); err == nil {
				t.Fatalf("unexpected profile for %s", prefix)
			}
		})
	}
}
