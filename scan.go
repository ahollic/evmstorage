package storagescan

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"math/big"
)

type SolidityTyp uint8

type GetValueStorageAtFunc func(s common.Hash) ([]byte, error)

// GenGetStorageValueFunc this is a wrapper for the storage at function
// Deprecated: Use Contract.GetStorageAt instead to reuse connections
func GenGetStorageValueFunc(ctx context.Context, rpcNode string, contractAddr common.Address) GetValueStorageAtFunc {
	cli, err := ethclient.DialContext(ctx, rpcNode)
	if err != nil {
		return func(s common.Hash) ([]byte, error) {
			return nil, fmt.Errorf("dial failed: %w", err)
		}
	}
	return func(s common.Hash) ([]byte, error) {
		value, err := cli.StorageAt(ctx, contractAddr, s, nil)
		if err != nil {
			return nil, fmt.Errorf("storage at failed: %w", err)
		}
		return value, nil
	}
}

type Variable interface {
	Typ() SolidityTyp

	Value(f GetValueStorageAtFunc) (interface{}, error)

	Len() uint

	Slot() common.Hash

	// WithSlot returns a copy of this variable with a different slot index
	WithSlot(slot common.Hash) Variable
}

// Type enumerator
const (
	IntTy SolidityTyp = iota
	UintTy
	BoolTy
	StringTy
	SliceTy
	ArrayTy
	MappingTy
	AddressTy
	BytesTy
	StructTy
)

func (t SolidityTyp) String() string {
	switch t {
	case IntTy:
		return "int"
	case UintTy:
		return "uint"
	case BoolTy:
		return "bool"
	case StringTy:
		return "string"
	case SliceTy:
		return "slice"
	case ArrayTy:
		return "array"
	case MappingTy:
		return "mapping"
	case AddressTy:
		return "address"
	case BytesTy:
		return "bytes"
	case StructTy:
		return "struct"
	default:
		return "unknown"
	}
}

type SolidityInt struct {
	SlotIndex common.Hash

	Length uint

	Offset uint
}

func (s SolidityInt) Typ() SolidityTyp {
	return IntTy
}

func (s SolidityInt) Value(f GetValueStorageAtFunc) (interface{}, error) {
	v, err := f(s.SlotIndex)
	if err != nil {
		return nil, err
	}

	vb := common.BytesToHash(v).Big()
	vb.Rsh(vb, s.Offset)

	// get mask for length
	mask := new(big.Int)
	mask.SetBit(mask, int(s.Length), 1).Sub(mask, big.NewInt(1))

	// get value by mask
	vb.And(vb, mask)

	// signBit is 0 if the value is positive and 1 if it is negative
	signBit := new(big.Int)
	signBit.Rsh(vb, s.Length-1)
	if signBit.Uint64() == 0 {
		return vb.Uint64(), nil

	} else {
		// flip the bits
		vb.Sub(vb, big.NewInt(1))
		r := make([]byte, 0)
		for _, b := range vb.Bytes() {
			r = append(r, ^b)
		}
		// convert back to big int
		return -new(big.Int).SetBytes(r).Int64(), nil
	}

}

func (s SolidityInt) Len() uint {
	return s.Length
}

func (s SolidityInt) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityInt) WithSlot(slot common.Hash) Variable {
	return &SolidityInt{
		SlotIndex: slot,
		Length:    s.Length,
		Offset:    s.Offset,
	}
}

type SolidityUint struct {
	SlotIndex common.Hash

	Length uint

	Offset uint
}

func (s SolidityUint) Typ() SolidityTyp {
	return UintTy
}

func (s SolidityUint) Value(f GetValueStorageAtFunc) (interface{}, error) {
	v, err := f(s.SlotIndex)
	if err != nil {
		return nil, err
	}
	vb := common.BytesToHash(v).Big()
	vb.Rsh(vb, s.Offset)

	mask := new(big.Int)
	mask.SetBit(mask, int(s.Length), 1).Sub(mask, big.NewInt(1))

	vb.And(vb, mask)

	// if vb > uint64 max, return string, else return uint64
	if vb.Cmp(big.NewInt(0).SetUint64(1<<64-1)) > 0 {
		return vb.String(), nil
	} else {
		return vb.Uint64(), nil
	}

}

func (s SolidityUint) Len() uint {
	return s.Length
}

func (s SolidityUint) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityUint) WithSlot(slot common.Hash) Variable {
	return &SolidityUint{
		SlotIndex: slot,
		Length:    s.Length,
		Offset:    s.Offset,
	}
}

type SolidityAddress struct {
	SlotIndex common.Hash

	Offset uint
}

func (s SolidityAddress) Typ() SolidityTyp {
	return AddressTy
}

func (s SolidityAddress) Value(f GetValueStorageAtFunc) (interface{}, error) {
	v, err := f(s.SlotIndex)
	if err != nil {
		return nil, err
	}
	vb := common.BytesToHash(v).Big()
	vb.Rsh(vb, s.Offset)

	lengthOffset := new(big.Int)
	lengthOffset.SetBit(lengthOffset, 160, 1).Sub(lengthOffset, big.NewInt(1))

	vb.And(vb, lengthOffset)

	return common.BytesToAddress(vb.Bytes()), nil
}

func (s SolidityAddress) Len() uint {
	return 160
}

func (s SolidityAddress) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityAddress) WithSlot(slot common.Hash) Variable {
	return &SolidityAddress{
		SlotIndex: slot,
		Offset:    s.Offset,
	}
}

type SolidityBool struct {
	SlotIndex common.Hash

	Offset uint
}

func (s SolidityBool) Typ() SolidityTyp {
	return BoolTy

}

func (s SolidityBool) Value(f GetValueStorageAtFunc) (interface{}, error) {
	v, err := f(s.SlotIndex)
	if err != nil {
		return nil, err
	}
	vb := common.BytesToHash(v).Big()
	vb.Rsh(vb, s.Offset)

	lengthOffset := new(big.Int)
	lengthOffset.SetBit(lengthOffset, 8, 1).Sub(lengthOffset, big.NewInt(1))

	vb.And(vb, lengthOffset)
	return vb.Uint64() == 1, nil

}

func (s SolidityBool) Len() uint {
	return 8
}

func (s SolidityBool) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityBool) WithSlot(slot common.Hash) Variable {
	return &SolidityBool{
		SlotIndex: slot,
		Offset:    s.Offset,
	}
}

type SolidityString struct {
	SlotIndex common.Hash
}

func (s SolidityString) Typ() SolidityTyp {
	return StringTy
}

// Value calculate the string length of the current slot record
// the length of the string exceeds 31 bytes (0x1f), and the entire slot stores the length of the string*2+1
// the length of the string does not exceed 31 bytes, the rightmost bit of the entire slot stores the character length*2, and the leftmost stores the string content
// if the last digit is odd then it is a long string, otherwise it is a short  string
func (s SolidityString) Value(f GetValueStorageAtFunc) (interface{}, error) {
	data, err := f(s.SlotIndex)
	if err != nil {
		return nil, err
	}
	v := common.BytesToHash(data).Big()

	// get the last digit of v
	lastDigit := v.Bit(0)

	//  equal to 1 means it is a long string
	if lastDigit == 1 {
		// get the current string length bit
		length := new(big.Int)
		length.Sub(v, big.NewInt(1)).Div(length, big.NewInt(2)).Mul(length, big.NewInt(8))

		remainB := new(big.Int)
		remainB.Mod(length, big.NewInt(256))

		slotNum := new(big.Int)
		if remainB.Uint64() == 0 {
			slotNum.Div(length, big.NewInt(256))
		} else {
			slotNum.Div(length, big.NewInt(256)).Add(slotNum, big.NewInt(1))
		}

		firstSlotIndex := crypto.Keccak256Hash(s.SlotIndex.Bytes())

		value, err := f(firstSlotIndex)
		if err != nil {
			return nil, err
		}

		for i := int64(1); i < slotNum.Int64()-1; i++ {
			nextSlot := new(big.Int)
			nextSlot.Add(firstSlotIndex.Big(), big.NewInt(i))
			var nextValue []byte
			nextValue, err = f(common.BigToHash(nextSlot))
			if err != nil {
				return nil, err
			}
			value = append(value, nextValue...)
		}

		lastSlotIndex := new(big.Int)
		lastSlotIndex.Add(firstSlotIndex.Big(), big.NewInt(slotNum.Int64()-1))

		lastSlotValue, err := f(common.BigToHash(lastSlotIndex))
		if err != nil {
			return nil, err
		}

		if remainB.Uint64() == 0 {
			value = append(value, lastSlotValue...)
		} else {
			// move right to get the final value
			lastValueBig := common.BytesToHash(lastSlotValue).Big()
			lastValueBig.Rsh(lastValueBig, 256-uint(remainB.Uint64()))
			value = append(value, lastValueBig.Bytes()...)
		}

		return string(value), nil
	} else {

		length := new(big.Int)
		length.And(v, big.NewInt(0xff))
		length.Div(length, big.NewInt(2)).Mul(length, big.NewInt(8))

		v.Rsh(v, 256-uint(length.Uint64()))

		return string(v.Bytes()), nil
	}

}

func (s SolidityString) Len() uint {
	return 256
}

func (s SolidityString) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityString) WithSlot(slot common.Hash) Variable {
	return &SolidityString{
		SlotIndex: slot,
	}
}

type SolidityBytes struct {
	SlotIndex common.Hash

	Length uint

	Offset uint
}

func (s SolidityBytes) Typ() SolidityTyp {
	return BytesTy
}

func (s SolidityBytes) Value(f GetValueStorageAtFunc) (interface{}, error) {
	v, err := f(s.SlotIndex)
	if err != nil {
		return nil, err
	}
	vb := common.BytesToHash(v).Big()
	vb.Rsh(vb, s.Offset)

	lengthOffset := new(big.Int)
	lengthOffset.SetBit(lengthOffset, int(s.Length), 1).Sub(lengthOffset, big.NewInt(1))

	vb.And(vb, lengthOffset)

	return string(common.TrimRightZeroes(vb.Bytes())), nil

}

func (s SolidityBytes) Len() uint {
	return s.Length
}

func (s SolidityBytes) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityBytes) WithSlot(slot common.Hash) Variable {
	return &SolidityBytes{
		SlotIndex: slot,
		Length:    s.Length,
		Offset:    s.Offset,
	}
}

// bytes = byte[] = uint8[]

type SoliditySlice struct {
	SlotIndex common.Hash

	UnitTyp Variable `json:"unit_typ"`
}

func (s SoliditySlice) Typ() SolidityTyp {
	return SliceTy
}

func (s SoliditySlice) Value(f GetValueStorageAtFunc) (interface{}, error) {
	lengthBytes, err := f(s.SlotIndex)
	if err != nil {
		return nil, err
	}
	length := common.BytesToHash(lengthBytes).Big().Uint64()
	valueSlotIndex := crypto.Keccak256Hash(s.SlotIndex.Bytes())

	switch s.UnitTyp.Typ() {
	case IntTy:
		si := s.UnitTyp.(*SolidityInt)
		return IntSliceValue{
			slotIndex:     valueSlotIndex,
			length:        length,
			uintBitLength: si.Length,
			f:             f,
		}, nil
	case UintTy:
		su := s.UnitTyp.(*SolidityUint)
		return UintSliceValue{
			slotIndex:     valueSlotIndex,
			length:        length,
			uintBitLength: su.Length,
			f:             f,
		}, nil
	case BytesTy:
		sb := s.UnitTyp.(*SolidityBytes)
		return BytesSliceValue{
			slotIndex:     valueSlotIndex,
			length:        length,
			uintBitLength: sb.Length,
			f:             f,
		}, nil
	case StructTy:
		ss := s.UnitTyp.(*SolidityStruct)
		return StructSliceValue{
			slotIndex:     valueSlotIndex,
			length:        length,
			filedValueMap: ss.FiledValueMap,
			f:             f,
		}, nil

	case BoolTy:
		return BoolSliceValue{
			slotIndex: valueSlotIndex,
			length:    length,
			f:         f,
		}, nil
	case StringTy:
		return StringSliceValue{
			slotIndex: valueSlotIndex,
			length:    length,
			f:         f,
		}, nil
	case AddressTy:
		return AddressSliceValue{
			slotIndex: valueSlotIndex,
			length:    length,
			f:         f,
		}, nil
	case SliceTy:
		{
			ss := s.UnitTyp.(*SoliditySlice)
			return ss.Value(f)

		}

	}
	return nil, nil

}

func (s SoliditySlice) Len() uint {
	return 256
}

func (s SoliditySlice) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SoliditySlice) WithSlot(slot common.Hash) Variable {
	return &SoliditySlice{
		SlotIndex: slot,
		UnitTyp:   s.UnitTyp,
	}
}

type SolidityArray struct {
	SlotIndex common.Hash

	UnitLength uint64 `json:"unit_length"`

	UnitTyp Variable `json:"unit_typ"`
}

func (s SolidityArray) Typ() SolidityTyp {
	return ArrayTy
}

func (s SolidityArray) Value(f GetValueStorageAtFunc) (interface{}, error) {
	switch s.UnitTyp.Typ() {
	case IntTy:
		si := s.UnitTyp.(*SolidityInt)
		return IntSliceValue{
			slotIndex:     s.SlotIndex,
			length:        s.UnitLength,
			uintBitLength: si.Length,
			f:             f,
		}, nil
	case UintTy:
		su := s.UnitTyp.(*SolidityUint)
		return UintSliceValue{
			slotIndex:     s.SlotIndex,
			length:        s.UnitLength,
			uintBitLength: su.Length,
			f:             f,
		}, nil
	case BytesTy:
		sb := s.UnitTyp.(*SolidityBytes)
		return BytesSliceValue{
			slotIndex:     s.SlotIndex,
			length:        s.UnitLength,
			uintBitLength: sb.Length,
			f:             f,
		}, nil
	case StructTy:
		ss := s.UnitTyp.(*SolidityStruct)
		return StructSliceValue{
			slotIndex:     s.SlotIndex,
			length:        s.UnitLength,
			filedValueMap: ss.FiledValueMap,
			f:             f,
		}, nil

	case BoolTy:
		return BoolSliceValue{
			length:    s.UnitLength,
			slotIndex: s.SlotIndex,
			f:         f,
		}, nil
	case StringTy:
		return StringSliceValue{
			length:    s.UnitLength,
			slotIndex: s.SlotIndex,
			f:         f,
		}, nil
	case AddressTy:
		return AddressSliceValue{
			length:    s.UnitLength,
			slotIndex: s.SlotIndex,
			f:         f,
		}, nil

	}

	return nil, nil

}

func (s SolidityArray) Len() uint {
	return uint(s.UnitLength) * s.UnitTyp.Len()
}

func (s SolidityArray) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityArray) WithSlot(slot common.Hash) Variable {
	return &SolidityArray{
		SlotIndex:  slot,
		UnitLength: s.UnitLength,
		UnitTyp:    s.UnitTyp,
	}
}

type SolidityStruct struct {
	SlotIndex common.Hash
	// field name and value mapping
	FiledValueMap map[string]Variable
}

func (s SolidityStruct) Typ() SolidityTyp {
	return StructTy
}

func (s SolidityStruct) Value(f GetValueStorageAtFunc) (interface{}, error) {
	return StructValue{
		baseSlotIndex: s.SlotIndex,
		filedValueMap: s.FiledValueMap,
		f:             f,
	}, nil

}

func (s SolidityStruct) Len() uint {
	var length uint
	for _, v := range s.FiledValueMap {
		length += v.Len()
	}
	return length
}

func (s SolidityStruct) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityStruct) WithSlot(slot common.Hash) Variable {
	return &SolidityStruct{
		SlotIndex:     slot,
		FiledValueMap: s.FiledValueMap,
	}
}

type SolidityMapping struct {
	SlotIndex common.Hash

	KeyTyp SolidityTyp

	ValueTyp Variable `json:"value_typ"`
}

func (s SolidityMapping) Typ() SolidityTyp {
	return MappingTy
}

func (s SolidityMapping) Value(f GetValueStorageAtFunc) (interface{}, error) {
	m := MappingValue{
		baseSlotIndex: s.SlotIndex,
		keyTyp:        s.KeyTyp,
		valueTyp:      s.ValueTyp,
		f:             f,
	}
	return m, nil

}

func (s SolidityMapping) Len() uint {
	return 256
}

func (s SolidityMapping) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityMapping) WithSlot(slot common.Hash) Variable {
	return &SolidityMapping{
		SlotIndex: slot,
		KeyTyp:    s.KeyTyp,
		ValueTyp:  s.ValueTyp,
	}
}
