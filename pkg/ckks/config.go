package ckks

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/filbertengyo/sisterpedia/config"
	"github.com/filbertengyo/sisterpedia/pkg/util"
	ckks "github.com/tuneinsight/lattigo/v6/schemes/ckks"
	"gopkg.in/yaml.v3"
)

// Profile is a named set of CKKS parameters loaded from config/profiles.yaml
// (currently "p1" and "p2"). Every key and ciphertext is bound to the profile
// it was made with, and objects of different profiles cannot be mixed.
//
// Obtain one with GetProfile or Profiles; the zero value is not usable.
type Profile struct {
	name            string
	logN            int
	logQ            []int
	logP            []int
	logDefaultScale int
	galoisKeyCount  int
	params          ckks.Parameters
}

// Name returns the profile's name, e.g. "p1".
func (p Profile) Name() string {
	return p.name
}

// LogN returns log2 of the ring degree N (13 for p1, 14 for p2).
func (p Profile) LogN() int {
	return p.logN
}

// LogQ returns the bit sizes of the ciphertext moduli q0..qL, one per level.
// The returned slice is a copy.
func (p Profile) LogQ() []int {
	return slices.Clone(p.logQ)
}

// LogP returns the bit sizes of the auxiliary key-switching moduli.
// The returned slice is a copy.
func (p Profile) LogP() []int {
	return slices.Clone(p.logP)
}

// LogDefaultScale returns log2 of the scale fresh ciphertexts are encoded with
// (40, i.e. 2^40, for both built-in profiles).
func (p Profile) LogDefaultScale() int {
	return p.logDefaultScale
}

// GaloisKeyCount returns the number of rotation (Galois) keys a keyset of
// this profile holds. The keys rotate by 1, 2, 4, ..., 2^(count-1) slots.
func (p Profile) GaloisKeyCount() int {
	return p.galoisKeyCount
}

// MaxLevel returns the level of a fresh ciphertext, which is also the number
// of multiplications (each followed by a rescale) it can go through.
func (p Profile) MaxLevel() int {
	return p.params.MaxLevel()
}

// Slots returns the number of values one ciphertext can hold (N/2).
func (p Profile) Slots() int {
	return p.params.MaxSlots()
}

// MarshalBinary implements encoding.BinaryMarshaler. The output is the
// profile's name as bytes; it never fails.
func (p Profile) MarshalBinary() ([]byte, error) {
	return []byte(p.Name()), nil
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler. data is a profile
// name as produced by MarshalBinary. It returns an error wrapping
// ErrInvalidProfile if no profile has that name.
func (p *Profile) UnmarshalBinary(data []byte) error {
	name := string(data)
	profile, err := GetProfile(name)
	if err != nil {
		return util.NewEmbeddedError(err.Error(), ErrInvalidProfile)
	}

	p.name = profile.Name()
	p.logN = profile.LogN()
	p.logQ = profile.LogQ()
	p.logP = profile.LogP()
	p.logDefaultScale = profile.LogDefaultScale()
	p.galoisKeyCount = profile.GaloisKeyCount()
	p.params = profile.params

	return nil
}

// MarshalJSON implements json.Marshaler. The output is the profile's name as
// a JSON string, e.g. "p1".
func (p Profile) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.Name())
}

// UnmarshalJSON implements json.Unmarshaler. data must be a JSON string
// naming a known profile; otherwise the error wraps ErrInvalidProfile.
func (p *Profile) UnmarshalJSON(data []byte) error {
	var name string
	err := json.Unmarshal(data, &name)
	if err != nil {
		return util.NewEmbeddedError(err.Error(), ErrInvalidProfile)
	}

	profile, err := GetProfile(name)
	if err != nil {
		return util.NewEmbeddedError(err.Error(), ErrInvalidProfile)
	}

	p.name = profile.Name()
	p.logN = profile.LogN()
	p.logQ = profile.LogQ()
	p.logP = profile.LogP()
	p.logDefaultScale = profile.LogDefaultScale()
	p.galoisKeyCount = profile.GaloisKeyCount()
	p.params = profile.params

	return nil
}

type profileConfig struct {
	LogN            int   `yaml:"log_n"`
	LogQ            []int `yaml:"log_q"`
	LogP            []int `yaml:"log_p"`
	LogDefaultScale int   `yaml:"log_default_scale"`
	GaloisKeyCount  int   `yaml:"galois_key_count"`
}

type profilesConfig struct {
	Profiles map[string]profileConfig `yaml:"profiles"`
}

var profiles map[string]Profile

func init() {
	profiles = make(map[string]Profile)

	var profilesConfig profilesConfig
	err := yaml.Unmarshal(config.Profiles, &profilesConfig)
	if err != nil {
		panic(err)
	}

	for name, profile := range profilesConfig.Profiles {
		params, err := ckks.NewParametersFromLiteral(ckks.ParametersLiteral{
			LogN:            profile.LogN,
			LogQ:            profile.LogQ,
			LogP:            profile.LogP,
			LogDefaultScale: profile.LogDefaultScale,
		})
		if err != nil {
			panic(err)
		}

		if profile.GaloisKeyCount < 0 || profile.GaloisKeyCount > params.LogMaxSlots() {
			panic(fmt.Sprintf("ckks profile %q: galois_key_count %d is out of range [0, %d]",
				name, profile.GaloisKeyCount, params.LogMaxSlots()))
		}

		profiles[name] = Profile{
			name:            name,
			logN:            profile.LogN,
			logQ:            profile.LogQ,
			logP:            profile.LogP,
			logDefaultScale: profile.LogDefaultScale,
			galoisKeyCount:  profile.GaloisKeyCount,
			params:          params,
		}
	}
}

// GetProfile returns the profile called name (e.g. "p1"). It returns an
// error wrapping ErrInvalidProfile if no such profile is configured.
func GetProfile(name string) (Profile, error) {
	profile, ok := profiles[name]

	if !ok {
		err := fmt.Errorf("ckks profile \"%s\" not found", name)
		return Profile{}, util.NewEmbeddedError(err.Error(), ErrInvalidProfile)
	}

	return profile, nil
}

// Profiles returns every configured profile, sorted by name.
func Profiles() []Profile {
	result := make([]Profile, 0, len(profiles))
	for _, profile := range profiles {
		result = append(result, profile)
	}

	slices.SortFunc(result, func(a, b Profile) int {
		return strings.Compare(a.Name(), b.Name())
	})

	return result
}

// LibraryVersion is the pinned Lattigo version (see go.mod).
const LibraryVersion = "github.com/tuneinsight/lattigo/v6 v6.2.0"
