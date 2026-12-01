package address

import (
	"errors"
	"fmt"

	btcec "github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
	xc "github.com/cordialsys/crosschain"
	xcaddress "github.com/cordialsys/crosschain/address"
	"github.com/cordialsys/crosschain/chain/bitcoin/params"
	log "github.com/sirupsen/logrus"
)

const (
	AddressTypeLegacy  xc.AddressFormat = "legacy"
	AddressTypeSegWit  xc.AddressFormat = "segwit"
	AddressTypeTaproot xc.AddressFormat = "taproot"
)

// AddressBuilder for Bitcoin
type AddressBuilder struct {
	params    *chaincfg.Params
	asset     *xc.ChainBaseConfig
	algorithm xc.SignatureType
	format    xc.AddressFormat
}

var _ xc.AddressBuilder = &AddressBuilder{}
var _ xc.AddressBuilderWithFormats = &AddressBuilder{}

type AddressDecoder interface {
	Decode(to xc.Address, params *chaincfg.Params) (btcutil.Address, error)
	PayToAddrScript(addr btcutil.Address) ([]byte, error)
}

type WithAddressDecoder interface {
	WithAddressDecoder(decoder AddressDecoder) WithAddressDecoder
}

type BtcAddressDecoder struct{}

var _ AddressDecoder = &BtcAddressDecoder{}

func (*BtcAddressDecoder) Decode(addr xc.Address, params *chaincfg.Params) (btcutil.Address, error) {
	return btcutil.DecodeAddress(string(addr), params)
}

func (*BtcAddressDecoder) PayToAddrScript(addr btcutil.Address) ([]byte, error) {
	return txscript.PayToAddrScript(addr)
}

func NewAddressDecoder() *BtcAddressDecoder {
	return &BtcAddressDecoder{}
}

// NewAddressBuilder creates a new Bitcoin AddressBuilder
func NewAddressBuilder(asset *xc.ChainBaseConfig, options ...xcaddress.AddressOption) (xc.AddressBuilder, error) {
	opts, err := xcaddress.NewAddressOptions(options...)
	if err != nil {
		return AddressBuilder{}, err
	}

	params, err := params.GetParams(asset)
	if err != nil {
		return AddressBuilder{}, err
	}

	algorithm, ok := opts.GetAlgorithmType()
	// Check if default algorithm is overridden
	if ok {
		if algorithm != xc.Schnorr && algorithm != xc.K256Sha256 {
			return AddressBuilder{}, fmt.Errorf("unsupported address type: %s", algorithm)
		}
	} else {
		algorithm = asset.Driver.SignatureAlgorithms()[0]
	}
	var format xc.AddressFormat
	switch algorithm {
	case xc.Schnorr:
		format = AddressTypeTaproot
	default:
		if asset.Driver == xc.DriverBitcoinLegacy {
			format = AddressTypeLegacy
		} else {
			format = AddressTypeSegWit
		}
	}

	log.Debugf("New bitcoin address builder with algorithm: %s", algorithm)
	builder := AddressBuilder{
		asset:     asset,
		params:    &params,
		algorithm: algorithm,
		format:    format,
	}
	if format, ok := opts.GetFormat(); ok {
		builder.format = format
		switch format {
		case AddressTypeLegacy:
			builder.algorithm = xc.K256Sha256
		case AddressTypeSegWit:
			builder.algorithm = xc.K256Sha256
		case AddressTypeTaproot:
			builder.algorithm = xc.Schnorr
		default:
			return AddressBuilder{}, fmt.Errorf("unsupported address type: %s", format)
		}
	}
	if asset.Driver == xc.DriverPearl && builder.format != AddressTypeTaproot {
		return AddressBuilder{}, fmt.Errorf("Pearl only supports taproot addresses")
	}
	return &builder, nil
}

func (ab AddressBuilder) GetSignatureAlgorithm() xc.SignatureType {
	return ab.algorithm
}

func (ab AddressBuilder) GetAddressType() xc.AddressFormat {
	return ab.format
}

func (ab AddressBuilder) GetLegacyAddress(publicKey []byte) (xc.Address, error) {
	address, err := btcutil.NewAddressPubKey(publicKey, ab.params)
	if err != nil {
		return "", err
	}

	return xc.Address(address.EncodeAddress()), nil
}
func (ab AddressBuilder) GetSegWitMultisigAddress(publicKey []byte) (xc.Address, error) {
	scriptHash := btcutil.Hash160(publicKey)
	addressPubKey, err := btcutil.NewAddressScriptHashFromHash(scriptHash, ab.params)
	if err != nil {
		return "", err
	}
	address := addressPubKey.EncodeAddress()
	return xc.Address(address), nil
}
func (ab AddressBuilder) GetSegWitAddress(publicKey []byte) (xc.Address, error) {
	scriptHash := btcutil.Hash160(publicKey)
	addressPubKey, err := btcutil.NewAddressWitnessPubKeyHash(scriptHash, ab.params)
	if err != nil {
		return "", err
	}
	address := addressPubKey.EncodeAddress()
	return xc.Address(address), nil
}

func (ab AddressBuilder) GetTaprootAddress(publicKey []byte) (xc.Address, error) {
	keyLen := len(publicKey)
	var normalizedKey []byte
	if keyLen == 32 {
		normalizedKey = publicKey[:]
	} else if keyLen == 33 {
		normalizedKey = publicKey[1:]
	} else {
		return "", fmt.Errorf("invalid key length, taproot only supports compressed public keys (32/33 bytes), got: %d", keyLen)
	}

	taprootAddress, err := btcutil.NewAddressTaproot(normalizedKey, ab.params)
	if err != nil {
		return "", err
	}
	address := taprootAddress.EncodeAddress()
	return xc.Address(address), nil
}

// GetAddressFromPublicKey returns an Address given a public key
func (ab AddressBuilder) GetAddressFromPublicKey(publicKeyBytes []byte) (xc.Address, error) {
	addressType := ab.GetAddressType()

	if len(publicKeyBytes) == 32 {
		// btcec.ParsePubKey requires there be a compressed '2' header
		withCompressedHeader := make([]byte, 33)
		withCompressedHeader[0] = 0x02
		copy(withCompressedHeader[1:], publicKeyBytes)
		publicKeyBytes = withCompressedHeader
	}
	pubkey, err := btcec.ParsePubKey(publicKeyBytes)
	if err != nil {
		return "", err
	}

	// force compressed format, BTC wallets should use uncompressed.
	publicKeyBytes = pubkey.SerializeCompressed()
	switch addressType {
	case AddressTypeLegacy:
		return ab.GetLegacyAddress(publicKeyBytes)
	case AddressTypeSegWit:
		return ab.GetSegWitAddress(publicKeyBytes)
	case AddressTypeTaproot:
		return ab.GetTaprootAddress(publicKeyBytes)
	default:
		return "", errors.New("failed to determine bitcoin address type")
	}
}
