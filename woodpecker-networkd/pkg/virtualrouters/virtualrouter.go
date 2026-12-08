package virtualrouters

import (
	"woodpecker-networkd/pkg/services"

	"github.com/containers/gvisor-tap-vsock/pkg/services/forwarder"
	"github.com/containers/gvisor-tap-vsock/pkg/tap"
	"gvisor.dev/gvisor/pkg/tcpip/stack"
)

type VirtualRouter struct {
	stack         *stack.Stack
	networkSwitch *tap.Switch
	//	servicesMux    http.Handler
	ipPool           *tap.IPPool
	portsForwarder   *forwarder.PortsForwarder
	servicesRegistry map[string]services.Service
}

func New() (*VirtualRouter, error) {
	var new_router VirtualRouter

	/*
		var endpoint stack.LinkEndpoint

		ipPool, err := tap.NewIPPool(configuration.Subnet)
		if err != nil {
			return nil, fmt.Errorf("cannot parse subnet CIDR: %w", err)
		}
		if err := ipPool.Reserve(configuration.GatewayIP, configuration.GatewayMacAddress); err != nil {
			return nil, fmt.Errorf("cannot reserve gateway IP: %w", err)
		}
		for ip, mac := range configuration.DHCPStaticLeases {
			if err := ipPool.Reserve(ip, mac); err != nil {
				return nil, fmt.Errorf("cannot reserve static lease IP %s: %w", ip, err)
			}
		}

		mtu := configuration.MTU
		if mtu < 0 || mtu > math.MaxInt32 {
			return nil, errors.New("mtu is out of range")
		}
		tapEndpoint, err := tap.NewLinkEndpoint(configuration.Debug, uint32(mtu), configuration.GatewayMacAddress, configuration.GatewayIP, configuration.GatewayVirtualIPs)
		if err != nil {
			return nil, fmt.Errorf("cannot create tap endpoint: %w", err)
		}
		networkSwitch := tap.NewSwitch(configuration.Debug)
		tapEndpoint.Connect(networkSwitch)
		networkSwitch.Connect(tapEndpoint)

		if configuration.CaptureFile != "" {
			_ = os.Remove(configuration.CaptureFile)
			fd, err := os.Create(configuration.CaptureFile)
			if err != nil {
				return nil, fmt.Errorf("cannot create capture file: %w", err)
			}
			endpoint, err = sniffer.NewWithWriter(tapEndpoint, fd, math.MaxUint32)
			if err != nil {
				return nil, fmt.Errorf("cannot create sniffer: %w", err)
			}
		} else {
			endpoint = tapEndpoint
		}
		stack, err := createStack(configuration, endpoint)
		if err != nil {
			return nil, fmt.Errorf("cannot create network stack: %w", err)
		}

		portsForwarder, err := createPortsForwarder(configuration, stack)
		if err != nil {
			return nil, fmt.Errorf("cannot create ports forwarder: %w", err)
		}
		mux, err := addServices(configuration, stack, ipPool, portsForwarder)
		if err != nil {
			return nil, fmt.Errorf("cannot add network services: %w", err)
		}
	*/

	return &new_router, nil
}

func (router *VirtualRouter) RegisterService(service services.Service) {
	router.servicesRegistry[service.Name] = service
}
