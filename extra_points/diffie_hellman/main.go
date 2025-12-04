package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// PrivateKey generates a random private key in the range [2, p-2]
func PrivateKey(p *big.Int) *big.Int {
	rangeSize := new(big.Int).Sub(p, big.NewInt(3))
	n, err := rand.Int(rand.Reader, rangeSize)
	if err != nil {
		panic(err)
	}
	return n.Add(n, big.NewInt(2))
}

// PublicKey computes the public key: g^privateKey mod p
func PublicKey(private, p, g *big.Int) *big.Int {
	return new(big.Int).Exp(g, private, p)
}

// SharedSecret computes the shared secret: publicKey^privateKey mod p
func SharedSecret(private, publicKey, p *big.Int) *big.Int {
	return new(big.Int).Exp(publicKey, private, p)
}

func main() {
	// Public parameters (agreed upon by both parties)
	// Safe prime number generated with `openssl prime -generate -bits 2048 -safe`
	primeNumber := "29796349245611242552041464391470238937565651205046931433906386957312008177981766577335741910416017445556785015943703704504739710336883754111690586554368370394615609207107511335719299002948104013331807662548366768239801224117517382786899183489587989087246557086615377174334743821455729812137439730131781606474866263977932417694022404686526246151907002547314079858245997104273101555925007877994679229360838738993124618276675433060425625387195846425076785467809345807160194746420678627692730027833168977532545670941268925812765615050830891889129565500125980997673802372006441723791423743580645597717551805231203124871083"
	p, err := new(big.Int).SetString(primeNumber, 10)
	if !err {
		panic(err)
	}
	g := big.NewInt(2) // Generator

	fmt.Println("Diffie-Hellman Key Exchange")
	fmt.Printf("Public parameters:\n")
	fmt.Printf("  Prime (p): %s\n", p.String())
	fmt.Printf("  Generator (g): %s\n\n", g.String())

	// Alice generates her keys
	alicePrivate := PrivateKey(p)
	alicePublic := PublicKey(alicePrivate, p, g)

	fmt.Printf("Alice:\n")
	fmt.Printf("  Private key: %s\n", alicePrivate.String())
	fmt.Printf("  Public key: %s\n\n", alicePublic.String())

	// Bob generates his keys
	bobPrivate := PrivateKey(p)
	bobPublic := PublicKey(bobPrivate, p, g)

	fmt.Printf("Bob:\n")
	fmt.Printf("  Private key: %s\n", bobPrivate.String())
	fmt.Printf("  Public key: %s\n\n", bobPublic.String())

	// Both parties compute the shared secret
	aliceShared := SharedSecret(alicePrivate, bobPublic, p)
	bobShared := SharedSecret(bobPrivate, alicePublic, p)

	fmt.Printf("Shared secrets:\n")
	fmt.Printf("  Alice's computed secret: %s\n", aliceShared.String())
	fmt.Printf("  Bob's computed secret: %s\n\n", bobShared.String())

	if aliceShared.Cmp(bobShared) == 0 {
		fmt.Println("Both parties computed the same shared secret.")
	} else {
		fmt.Println("Shared secrets do not match.")
	}
}
