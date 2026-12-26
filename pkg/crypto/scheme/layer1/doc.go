// Package message is used to create network messages for the purpose of confirming integrity and proof of work.
//
// The main purpose of the message is the possibility of retransmission with verification by the network key and hide the structure of the true layer2.
/*
	NETWORK MESSAGE FORMAT

	E( K1, P || M )
	where
		P = PoW( MAC( K2, M ) )
		K1, K2 = KDF( K )
		where
			E - encrypt
			S - salt
			K - network key
			M - message bytes

	// TODO:
	Scheme: https://github.com/number571/go-peer/blob/master/images/go-peer_layer1_layer2.jpg
*/
package layer1
