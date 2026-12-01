package drivers_test

import (
	stderrors "errors"
	"fmt"
	"strings"
	"testing"
	"time"

	xc "github.com/cordialsys/crosschain"
	xcaddress "github.com/cordialsys/crosschain/address"
	aptostxinput "github.com/cordialsys/crosschain/chain/aptos/tx_input"
	bitcointxinput "github.com/cordialsys/crosschain/chain/bitcoin/tx_input"
	cosmostxinput "github.com/cordialsys/crosschain/chain/cosmos/tx_input"
	evmtxinput "github.com/cordialsys/crosschain/chain/evm/tx_input"
	substratetxinput "github.com/cordialsys/crosschain/chain/substrate/tx_input"
	"github.com/cordialsys/crosschain/factory"

	"github.com/cordialsys/crosschain/chain/evm_legacy"
	solanatxinput "github.com/cordialsys/crosschain/chain/solana/tx_input"
	"github.com/cordialsys/crosschain/chain/sui"
	"github.com/cordialsys/crosschain/chain/ton"
	tron_input "github.com/cordialsys/crosschain/chain/tron/txinput"
	xrp "github.com/cordialsys/crosschain/chain/xrp/tx_input"
	cantonclientconfig "github.com/cordialsys/crosschain/client/canton"
	"github.com/cordialsys/crosschain/client/errors"
	"github.com/cordialsys/crosschain/factory/drivers"
	"github.com/cordialsys/crosschain/factory/drivers/registry"
	"github.com/cordialsys/crosschain/factory/signer"

	"github.com/stretchr/testify/suite"
)

// We must reference all the tx-inputs here to ensure they register their tx-inputs,
// otherwise the tests may skip compiling & loading them
var LoadedTxInputs = []xc.TxInput{
	&aptostxinput.TxInput{},
	&bitcointxinput.TxInput{},
	&cosmostxinput.TxInput{},
	&evmtxinput.TxInput{},
	&evm_legacy.TxInput{},
	&solanatxinput.TxInput{},
	&substratetxinput.TxInput{},
	&sui.TxInput{},
	&ton.TxInput{},
	&tron_input.TxInput{},
	&xrp.TxInput{},
	&bitcointxinput.MultiTransferInput{},
}

type CrosschainTestSuite struct {
	suite.Suite
	TestNativeAssets []xc.NativeAsset
}

func (s *CrosschainTestSuite) SetupTest() {
}

func TestExampleTestSuite(t *testing.T) {
	suite.Run(t, new(CrosschainTestSuite))
}

func createChainFor(driver xc.Driver) *xc.ChainConfig {
	fakeAsset := xc.NewChainConfig("", driver)
	if driver == xc.DriverPearl {
		fakeAsset.Chain = xc.PRL
	}

	if driver == xc.DriverBitcoin {
		fakeAsset.Chain = "BTC"
		fakeAsset.Auth2 = "env:SECRET_X"
	}
	if driver == xc.DriverBitcoinLegacy {
		fakeAsset.Chain = "DOGE"
		fakeAsset.Auth2 = "env:SECRET_X"
	}
	if driver == xc.DriverBitcoinCash {
		fakeAsset.Chain = "BCH"
		fakeAsset.Auth2 = "env:SECRET_X"
	}
	if driver == xc.DriverZcash {
		fakeAsset.Chain = "ZEC"
	}
	if driver == xc.DriverSubstrate {
		fakeAsset.ChainPrefix = "0"
	}
	if driver == xc.DriverXlm {
		fakeAsset.ChainID = "Test SDF Network ; September 2015"
		fakeAsset.TransactionActiveTime = time.Duration(500)
		fakeAsset.GasBudgetDefault = xc.NewAmountHumanReadableFromFloat(2.0)
	}
	if driver == xc.DriverTron {
		fakeAsset.GasBudgetDefault = xc.NewAmountHumanReadableFromFloat(2.0)
	}
	if driver == xc.DriverHedera {
		fakeAsset.ChainID = "0.0.3"
	}
	if driver == xc.DriverCanton {
		fakeAsset.URL = "https://canton.example.com"
		fakeAsset.CantonConfig = &cantonclientconfig.CantonConfig{
			KeycloakURL:           "raw:https://keycloak.example.com/auth",
			KeycloakRealm:         "raw:test-realm",
			ValidatorClientID:     "validator-bob",
			ValidatorClientSecret: "raw:validator:test-secret",
			RestAPIURL:            "raw:https://wallet.example.com",
			ScanProxyURL:          "raw:https://scan-proxy.example.com",
			ScanAPIURL:            "raw:https://scan-api.example.com",
			CatalystUsername:      "catalyst-username",
			CatalystPassword:      "raw:catalyst:test-secret",
		}
	}
	if driver == xc.DriverSui {
		fakeAsset.URL = "https://fullnode.mainnet.sui.io:443"
	}
	if driver == xc.DriverVeChain {
		fakeAsset.URL = "https://mainnet.vechain.org"
	}
	if driver == xc.DriverMonero {
		// Monero requires a private view key and an indexer URL for the
		// client, plus a view key for the address builder / signer.  Dev-only
		// canonical scalar so tests don't depend on entropy.
		fakeAsset.URL = "http://monerod.example"
		fakeAsset.IndexerUrl = "http://lws.example"
		fakeAsset.ViewKey = "ca4cb494a26e6780ef43746bd01b73b4a4595dc2dc8b442994e8c081b7cd960b"
	}
	return fakeAsset
}

func (s *CrosschainTestSuite) TestAllNewClient() {
	require := s.Require()

	for _, driver := range xc.SupportedDrivers {
		// TODO: these require custom params or live auth for NewClient
		if driver == xc.DriverAptos || driver == xc.DriverSubstrate || driver == xc.DriverCanton {
			continue
		}

		res, err := drivers.NewClient(createChainFor(driver), driver)
		require.NoError(err, "Missing driver for NewClient: "+string(driver))
		require.NotNil(res)
	}
}

func (s *CrosschainTestSuite) TestAllNewTxInput() {
	require := s.Require()
	_, err := drivers.NewTxInput("randomthing")
	require.Error(err)

	require.GreaterOrEqual(len(registry.GetSupportedBaseTxInputs()), 1, "no registered base variants")

	for _, driver := range xc.SupportedDrivers {
		fmt.Println("driver: ", driver)
		input, err := drivers.NewTxInput(driver)
		require.NoError(err, "Missing tx-input definition: "+driver)
		require.NotNil(input)

		// no panics
		_ = input.IndependentOf(nil)
		_ = input.SafeFromDoubleSend(nil)

		// marshals
		bz, err := drivers.MarshalTxInput(input)
		require.NoError(err)

		input2, err := drivers.UnmarshalTxInput(bz)
		require.NoError(err)

		// ensure same concrete type back
		require.Equal(fmt.Sprintf("%T", input), fmt.Sprintf("%T", input2))
	}
}

func (s *CrosschainTestSuite) TestAllNewStakingInput() {
	require := s.Require()
	_, err := drivers.NewVariantInput("randomthing")
	require.Error(err)

	fmt.Println("test")
	require.GreaterOrEqual(len(registry.GetSupportedTxVariants()), 1, "no registered staking variants")

	type testcase struct {
		variants []xc.TxVariantInput
	}
	testcases := []testcase{
		{
			variants: registry.GetSupportedTxVariants(),
		},
	}

	for _, v := range testcases {
		for _, variant := range v.variants {

			require.NotEmpty(variant.GetVariant(), "must have a unique type defined")

			input, err := drivers.NewVariantInput(variant.GetVariant())
			require.NoError(err, "Missing TxInput for variant : "+variant.GetVariant())
			require.NotNil(input)

			// marshals
			bz, err := drivers.MarshalVariantInput(input)
			require.NoError(err)

			input2, err := drivers.UnmarshalVariantInput(bz)
			require.NoError(err)

			// UnmarshalTxInput should support unmarshaling variant tx inputs as they embed the base tx input
			input3, err := drivers.UnmarshalTxInput(bz)
			require.NoError(err)

			// Marshaling using the base tx input method should work
			bz2, err := drivers.MarshalTxInput(input)
			require.NoError(err)
			require.Equal(string(bz), string(bz2))

			// ensure same concrete type back
			require.Equal(fmt.Sprintf("%T", input), fmt.Sprintf("%T", input2))
			require.Equal(fmt.Sprintf("%T", input), fmt.Sprintf("%T", input3))

			inputType := strings.Split(string(variant.GetVariant()), "/")[2]

			switch inputType {
			case "staking":
				_, err := drivers.UnmarshalStakingInput(bz)
				require.NoError(err)
			case "unstaking":
				_, err := drivers.UnmarshalUnstakingInput(bz)
				require.NoError(err)
			case "withdrawing":
				_, err := drivers.UnmarshalWithdrawingInput(bz)
				require.NoError(err)
			case "multi-transfer":
				_, err := drivers.UnmarshalMultiTransferInput(bz)
				require.NoError(err)
			case "calling":
				_, err := drivers.UnmarshalCallInput(bz)
				require.NoError(err)
			case "create-account":
				_, err := drivers.UnmarshalCreateAccountInput(bz)
				require.NoError(err)
			default:
				require.Fail("unexpected txType ", inputType)
			}
		}
	}
}
func (s *CrosschainTestSuite) TestStakingVariants() {
	require := s.Require()

	variants := map[xc.TxVariantInputType]bool{}
	for _, variant := range registry.GetSupportedTxVariants() {
		variantType := variant.GetVariant()
		parts := strings.Split(string(variantType), "/")
		inputColumns := []string{"staking", "unstaking", "withdrawing", "multi-transfer", "calling", "create-account"}
		require.Len(parts, 4, "variant must be in format drivers/:driver/[ "+strings.Join(inputColumns, "|")+" ]/:id")
		require.Equal("drivers", parts[0])
		require.Contains(inputColumns, parts[2], "input type column must be one of: "+strings.Join(inputColumns, ", "))
		// test driver is valid
		require.NotEmpty(xc.Driver(parts[1]).SignatureAlgorithms(), "driver is not valid")
		require.NotEmpty(parts[3], "missing ID")

		require.NotEmpty(variantType.Driver())
		require.NotEmpty(variantType.Driver().SignatureAlgorithms(), "driver is not valid")
		require.NotEmpty(variantType.Variant(), "tx variant input does not have an id / variant set.")

		if _, ok := variants[variantType]; ok {
			require.Fail("duplicate staking variant %s", variant)
		}
		variants[variantType] = true

	}
}

func (s *CrosschainTestSuite) TestAllNewTxBuilder() {
	require := s.Require()

	for _, driver := range xc.SupportedDrivers {
		// TODO: these require custom params for NewTxBuilder
		if driver == xc.DriverBitcoin {
			continue
		}
		res, err := drivers.NewTxBuilder(createChainFor(driver).Base())
		require.NoError(err, "Missing driver for NewTxBuilder: "+driver)
		require.NotNil(res)
	}
}

func (s *CrosschainTestSuite) TestAllNewAddressBuilder() {
	require := s.Require()

	factory := factory.NewDefaultFactory()

	for _, chainCfg := range factory.GetAllChains() {
		driver := chainCfg.Driver
		// Chain-level defaults (e.g. Monero's view key from client config)
		// must be plumbed to signer/address builder via options - the factory
		// no longer auto-injects.
		var chainOpts []xcaddress.AddressOption
		if chainCfg.ChainClientConfig != nil && chainCfg.ChainClientConfig.ViewKey != "" {
			chainOpts = append(chainOpts, xcaddress.OptionViewKey(chainCfg.ChainClientConfig.ViewKey))
		}
		addressBuilder, err := drivers.NewAddressBuilder(chainCfg.Base(), chainOpts...)
		require.NoError(err, "Missing driver for NewAddressBuilder: "+driver)
		require.NotNil(addressBuilder)

		// verify address validation is defined and connected
		err = drivers.ValidateAddress(createChainFor(driver).Base(), "not a valid address")
		require.Error(err)
		require.False(stderrors.Is(err, drivers.ErrNoAddressValidation), "missing address validation for: "+driver)

		// verify valid address is accepted for all known formats
		testSecret := "cbfffd116c66668df349e724719a160fdb30808157c0242ba0f21d2222c284a9"
		signer, err := signer.New(driver, testSecret, chainCfg.Base(), chainOpts...)
		require.NoError(err)
		publicKey, err := signer.PublicKey()
		require.NoError(err)

		addressBuilders := []xc.AddressBuilder{
			addressBuilder,
		}
		for _, format := range chainCfg.Address.Formats {
			opts := append([]xcaddress.AddressOption{}, chainOpts...)
			opts = append(opts, xcaddress.OptionFormat(xc.AddressFormat(format)))
			builder, err := drivers.NewAddressBuilder(chainCfg.Base(), opts...)
			require.NoError(err)
			addressBuilders = append(addressBuilders, builder)
		}
		for _, builder := range addressBuilders {
			address, err := builder.GetAddressFromPublicKey(publicKey)
			require.NoError(err)
			// validate the derived address
			err = drivers.ValidateAddress(chainCfg.Base(), address)
			require.NoError(err, "failed to validate derived address '%s' for: %s", driver, address)
		}
	}

	err := drivers.ValidateAddress(createChainFor("not-a-valid-driver").Base(), "not a valid address")
	require.True(stderrors.Is(err, drivers.ErrNoAddressValidation), "did not return expected error for invalid chain")
}

func (s *CrosschainTestSuite) TestAllCheckError() {
	require := s.Require()

	for _, driver := range xc.SupportedDrivers {
		anError := drivers.CheckError(driver, fmt.Errorf("eof"))
		require.NotEqual(anError, errors.UnknownError, "Missing driver for CheckError: "+driver)
		require.NotEqual(anError, "", "Missing driver for CheckError: "+driver)
	}
}

// If this test is failing, make sure you've imported your TxInput implementation with the others at the top of this file.
func (s *CrosschainTestSuite) TestAllTxInputSerDeser() {
	require := s.Require()
	require.GreaterOrEqual(len(registry.GetSupportedBaseTxInputs()), 1, "no registered base variants")

	for _, driver := range xc.SupportedDrivers {
		var input xc.TxInput
		input, err := drivers.NewTxInput(driver)
		require.NoError(err)
		bz, err := drivers.MarshalTxInput(input)
		require.NoError(err)
		_, err = drivers.UnmarshalTxInput(bz)
		require.NoError(err)
	}
}

func (s *CrosschainTestSuite) TestSigAlg() {
	require := s.Require()
	for _, driver := range xc.SupportedDrivers {
		require.NotEmpty(driver.SignatureAlgorithms())
	}
}
