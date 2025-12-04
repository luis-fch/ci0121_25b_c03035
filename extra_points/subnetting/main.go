package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"math"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
)

// SubnetRequest represents a single requirement from the user (e.g., "Range A needs 16 hosts")
type SubnetRequest struct {
	Name        string
	NeededHosts int
	// Calculated fields
	BlockSize     uint32
	PrefixLen     int
	NetworkIP     uint32
	BroadcastIP   uint32
	FirstUsableIP uint32
	LastUsableIP  uint32
	Mask          string
}

// Global flag to track if we padded for alignment
var paddingOccurred bool

// parseRanges converts "A:16,B:127" into a slice of structs
func parseRanges(input string) ([]SubnetRequest, error) {
	parts := strings.Split(input, ",")
	var reqs []SubnetRequest

	for _, p := range parts {
		data := strings.Split(strings.TrimSpace(p), ":")
		if len(data) != 2 {
			return nil, fmt.Errorf("invalid format for '%s', expected Name:Count", p)
		}
		count, err := strconv.Atoi(data[1])
		if err != nil {
			return nil, fmt.Errorf("invalid number in '%s'", p)
		}
		reqs = append(reqs, SubnetRequest{
			Name:        data[0],
			NeededHosts: count,
		})
	}
	return reqs, nil
}

// sortRequests sorts the slice in place based on BlockSize
func sortRequests(reqs []SubnetRequest, order string) {
	sort.Slice(reqs, func(i, j int) bool {
		if order == "asc" {
			return reqs[i].BlockSize < reqs[j].BlockSize
		}
		return reqs[i].BlockSize > reqs[j].BlockSize
	})
}

// nextPowerOf2 finds the next power of 2 >= n
func nextPowerOf2(n uint32) uint32 {
	if n == 0 {
		return 1
	}
	// If n is already a power of 2, return it
	if (n & (n - 1)) == 0 {
		return n
	}
	// Bit shifting trick to fill bits
	// Taken from: https://graphics.stanford.edu/%7Eseander/bithacks.html#RoundUpPowerOf2
	n--
	n |= n >> 1
	n |= n >> 2
	n |= n >> 4
	n |= n >> 8
	n |= n >> 16
	n++
	return n
}

// ipToUint32 converts net.IP to uint32
func ipToUint32(ip net.IP) uint32 {
	ip = ip.To4()
	return binary.BigEndian.Uint32(ip)
}

// uint32ToIP converts uint32 back to string IP
func uint32ToIP(n uint32) string {
	ip := make(net.IP, 4)
	binary.BigEndian.PutUint32(ip, n)
	return ip.String()
}

func main() {
	// Command-line flags
	baseIPStr := flag.String("base", "192.168.24.0", "The starting Base IP address")
	rangesStr := flag.String("ranges", "A:16,B:127,C:30,D:15,E:63,F:7", "Comma-separated list of Name:Hosts (e.g., 'A:16,B:127')")
	orderStr := flag.String("order", "desc", "Sort order: 'desc' (Largest to Smallest) or 'asc' (Smallest to Largest)")
	flag.Parse()

	baseIP := net.ParseIP(*baseIPStr)
	if baseIP == nil {
		fmt.Println("Invalid Base IP address")
		return
	}
	currentIPVal := ipToUint32(baseIP)

	requests, err := parseRanges(*rangesStr)
	if err != nil {
		fmt.Printf("Error parsing ranges: %v\n", err)
		return
	}

	for i := range requests {
		// Needs = Hosts + 1 (Network) + 1 (Broadcast)
		reqSize := requests[i].NeededHosts + 2
		requests[i].BlockSize = nextPowerOf2(uint32(reqSize))

		// Calculate CIDR prefix (e.g., 256 -> /24, 32 -> /27)
		// 32 - Log2(BlockSize)
		bits := math.Log2(float64(requests[i].BlockSize))
		requests[i].PrefixLen = 32 - int(bits)
	}

	sortRequests(requests, *orderStr)

	// Use tabwriter to print the results nicely
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	_, err = fmt.Fprintln(w, "Name\tNeeded\tAllocated\tMask\tSubnet Address\tBroadcast\tUsable Range")
	if err != nil {
		return
	}
	_, err = fmt.Fprintln(w, "----\t------\t---------\t----\t--------------\t---------\t------------")
	if err != nil {
		return
	}

	for i := range requests {
		req := &requests[i]

		// ALIGNMENT CHECK
		remainder := currentIPVal % req.BlockSize
		if remainder != 0 {
			padding := req.BlockSize - remainder
			// Advance the IP to the next valid boundary
			currentIPVal += padding
			paddingOccurred = true
		}

		// Assign Network Details
		req.NetworkIP = currentIPVal
		req.BroadcastIP = currentIPVal + req.BlockSize - 1
		req.FirstUsableIP = req.NetworkIP + 1
		req.LastUsableIP = req.BroadcastIP - 1

		// Create the Mask string (e.g., /24)
		req.Mask = fmt.Sprintf("/%d", req.PrefixLen)

		_, printErr := fmt.Fprintf(w, "%s\t%d\t%d\t%s\t%s\t%s\t%s - %s\n",
			req.Name,
			req.NeededHosts,
			req.BlockSize,
			req.Mask,
			uint32ToIP(req.NetworkIP),
			uint32ToIP(req.BroadcastIP),
			uint32ToIP(req.FirstUsableIP),
			uint32ToIP(req.LastUsableIP),
		)
		if printErr != nil {
			return
		}

		// Move the current IP to the next available block
		currentIPVal += req.BlockSize
	}

	err = w.Flush()
	if err != nil {
		return
	}

	if paddingOccurred && *orderStr == "asc" {
		fmt.Println("\nSome address space was skipped (padded) to maintain alignment.")
		fmt.Println("This is common when sorting Smallest-to-Largest. Use 'desc' for optimal packing.")
	}
}
