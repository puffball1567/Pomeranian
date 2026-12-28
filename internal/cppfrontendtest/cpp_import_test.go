package cppfrontendtest

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const cppImportSource = `import cpp { Add as Sum, Change, Reset, Calls, SumView, EmptyView, RowsView, TextBytes, ReverseText, AppendText, Narrow, Widen, Maximum, Sequence, ReverseSequence, EmptySequence, MinimumLiteral, MaximumLiteral, CopyRows, CopyEmpty, FixedSum, FixedEmpty, FixedRows, CStringBytes, JoinWords, SwapWordRows, EmptyWords, CopyText, CopyWordRows, CopyNoWords, TextTypeSize, WordSpan, WordFixedSpan, EmptyWordSpan, EmptyWordFixedSpan, WordRowSpan, BufferMix, EmptyBufferMix, ByteBuffer, EmptyByteBuffer, StringBuffer, EchoView, EmptyBorrowedView, TextRef, WordsRef, IntegerRef, WordsSpanResult, WordsFixedResult, EmptySpanResult, EmptyFixedResult } from "demo";
function Evaluate(x:int64):int64{
 Reset();const input=[uint64(x),uint64(3)];const changed=Change(input,Sum(1,2));
 assert(input[0]==uint64(x));const total=Sum(changed[0],Sum(changed[1],4));assert(Calls()==uint64(4));
 {const Sum=(a:uint64,b:uint64):uint64=>a-b;assert(Sum(4,1)==uint64(3));}
 const empty:[0]uint64=[];assert(EmptyView(empty)==uint64(0));
 assert(SumView(input)==uint64(x)+uint64(3));
 const rows=[input,changed];const viewed=RowsView(rows);assert(rows[0]==input);assert(Calls()==uint64(7));
 const text="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"+formatInteger(uint64(x))+"\0\xff";
 const bytes=TextBytes(text);assert(TextBytes("")==uint64(0));assert(Calls()==uint64(9));
 assert(text[len(text)-1]==uint8(255));
 const reversed=ReverseText(text);assert(len(reversed)==len(text));
 for(let i=0;i<len(text);i++){assert(reversed[i]==text[len(text)-1-i]);}
 assert(ReverseText("")=="");assert(ReverseText("abc")=="cba");
 const restored=ReverseText(reversed);assert(restored==text);
 let checksum=uint64(0);for(let i=0;i<len(reversed);i++){checksum+=uint64(reversed[i])*uint64(i+1);}
 assert(Calls()==uint64(13));
 const doubled=AppendText(text,text);assert(doubled==text+text);assert(restored==text);
 assert(AppendText("","")=="");assert(AppendText("a","bc")=="abc");
 assert(AppendText(ReverseText("abc"),"d")=="cbad");assert(Calls()==uint64(18));
 assert(text[len(text)-1]==uint8(255));
 for(let i=0;i<len(doubled);i++){checksum+=uint64(doubled[i])*uint64(i+1);}
 const narrow=Narrow(uint64(x));const wide=Widen(narrow);const maximum=Maximum(x,int64(-10));
 assert(wide==uint64(uint32(uint64(x))));assert(maximum==(x>int64(-10)?x:int64(-10)));
 assert(Calls()==uint64(21));
 const sequence=Sequence(uint64(x));const backwards=ReverseSequence(uint64(x));
 assert(sequence[0]==uint64(x));assert(sequence[1]==uint64(x)+uint64(1));
 assert(backwards[0]==sequence[1]);assert(backwards[1]==sequence[0]);
 assert(len(EmptySequence(uint64(x)))==0);
 assert(MinimumLiteral()==int64(-9223372036854775808));assert(MaximumLiteral()==uint64(18446744073709551615));
 assert(Calls()==uint64(26));
 let copied=CopyRows(rows);assert(copied==rows);copied[0][0]+=uint64(1);assert(rows[0]==input);
 assert(len(CopyEmpty(empty))==0);const fixed=FixedRows(copied)+FixedSum(input);assert(FixedEmpty(empty)==uint64(0));
 assert(Calls()==uint64(31));
 const ctext="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"+formatInteger(uint64(x))+"\xff";
 const cbytes=CStringBytes(ctext);assert(CStringBytes("")==uint64(0));assert(CStringBytes("abc")==uint64(294));assert(Calls()==uint64(34));
 const words=[text,"a\0z"];let joined=JoinWords(words,words);
 assert(joined[0]==text+"a\0z");assert(joined[1]=="a\0z"+text);joined[0]+="!";
 assert(words[0]==text);const wordRows=[words,joined];let swapped=SwapWordRows(wordRows);
 assert(swapped[0]==joined);assert(swapped[1]==words);swapped[0][0]="changed";assert(wordRows[1]==joined);
 const noWords:[0]string=[];assert(len(EmptyWords(noWords))==0);assert(Calls()==uint64(37));
 let wordSum=uint64(0);for(const word of joined){for(const byte of word){wordSum+=uint64(byte);}}
 let copyText=CopyText(text);copyText+="!";assert(text==restored);
 let copyRows=CopyWordRows(wordRows);copyRows[0][0]="template";assert(wordRows[0][0]==text);assert(copyRows[1]==joined);
 assert(len(CopyNoWords(noWords))==0);assert(TextTypeSize()>uint64(0));assert(Calls()==uint64(41));
 let templateSum=uint64(0);for(const byte of copyText){templateSum+=uint64(byte);}for(const byte of copyRows[1][0]){templateSum+=uint64(byte);}
 const spanWords=WordSpan(words);assert(WordFixedSpan(words)==spanWords);
 assert(EmptyWordSpan(noWords)==uint64(0));assert(EmptyWordFixedSpan(noWords)==uint64(0));
 const spanRows=WordRowSpan(wordRows);assert(words[0]==text);assert(wordRows[1]==joined);assert(Calls()==uint64(46));
 const bufferBytes=[uint8(0),uint8(255),uint8(uint64(x))];const emptyBytes:[0]uint8=[];
 const mixed=BufferMix(input,uint64(7),bufferBytes);const emptyMixed=EmptyBufferMix(empty,uint64(9),bufferBytes);
 const byteSum=ByteBuffer(bufferBytes);assert(EmptyByteBuffer(emptyBytes)==uint64(0));assert(Calls()==uint64(50));
 assert(input[0]==uint64(x));assert(bufferBytes[1]==uint8(255));
 const stringSum=StringBuffer(text,uint64(7),"a\0\xff");
 assert(StringBuffer("",uint64(9),"")==uint64(9));
 assert(StringBuffer("a",uint64(0),"bc")==uint64(294));
 assert(text==restored);assert(Calls()==uint64(53));
 let viewCopy=EchoView(text);assert(viewCopy==text);viewCopy+="!";
 assert(text==restored);assert(EchoView("a\0\xff")=="a\0\xff");
 assert(EchoView("")=="");assert(EmptyBorrowedView()=="");
 assert(EchoView(ReverseText("abc"))=="cba");assert(Calls()==uint64(59));
 let viewSum=uint64(0);for(const byte of viewCopy){viewSum+=uint64(byte);}
 let referenceText=TextRef(text);assert(referenceText==text);referenceText+="!";
 let referenceWords=WordsRef(words);assert(referenceWords==words);referenceWords[0]+="?";
 assert(words[0]==text);assert(TextRef("")=="");assert(TextRef("a\0\xff")=="a\0\xff");
 const referenceInt=IntegerRef(x);assert(referenceInt==x);assert(Calls()==uint64(64));
 let referenceSum=uint64(referenceInt);for(const byte of referenceText){referenceSum+=uint64(byte);}
 for(const word of referenceWords){for(const byte of word){referenceSum+=uint64(byte);}}
 let spanResult=WordsSpanResult(words);assert(spanResult==words);spanResult[0]+="!";
 let fixedResult=WordsFixedResult(words);assert(fixedResult==words);fixedResult[1]+="?";
 assert(words[0]==text);assert(words[1]=="a\0z");assert(len(EmptySpanResult())==0);assert(len(EmptyFixedResult())==0);
 assert(Calls()==uint64(68));let spanResultSum=uint64(0);
 for(const word of spanResult){for(const byte of word){spanResultSum+=uint64(byte);}}
 for(const word of fixedResult){for(const byte of word){spanResultSum+=uint64(byte);}}
 return int64(total+viewed+bytes+checksum+wide+uint64(maximum)+sequence[0]+sequence[1]+backwards[0]+backwards[1]+fixed+cbytes+wordSum+templateSum+spanWords+spanRows+mixed+emptyMixed+byteSum+stringSum+viewSum+referenceSum+spanResultSum);
}function result():int64{return Evaluate(5);}`

func cppImportCatalog(t *testing.T) string {
	t.Helper()
	type binding struct {
		Name       string          `json:"name"`
		Parameters []kir.Value     `json:"parameters"`
		Result     kir.Type        `json:"result"`
		Contract   *kir.ForeignCPP `json:"contract"`
	}
	var functions []binding
	add := func(name, symbol string, result kir.Type, types []kir.Type, modes []string) {
		f := binding{Name: name, Result: result, Contract: &kir.ForeignCPP{Header: "cpp_import.hpp", Symbol: "import_demo::" + symbol, Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous test fixture; references are read only and never retained.", ParameterPassing: modes, NoEscape: len(modes) != 0}}
		if result == kir.TypeString {
			f.Contract.ResultPassing = "string-value"
		}
		f.Contract.NoEscape = false
		for _, mode := range modes {
			if mode == "const-ref" || mode == "const-span" || mode == "const-span-fixed" || mode == "string-view" || mode == "string-const-ref" || mode == "c-string" || mode == "array-const-ref" || mode == "array-const-span" || mode == "array-const-span-fixed" || mode == "const-buffer" || mode == "string-buffer" {
				f.Contract.NoEscape = true
			}
		}
		for i, typ := range types {
			f.Parameters = append(f.Parameters, kir.Value{Name: fmt.Sprintf("p%d", i), Type: typ})
		}
		functions = append(functions, f)
	}
	add("Add", "add", kir.TypeU64, []kir.Type{kir.TypeU64, kir.TypeU64}, []string{"const-ref", "value"})
	add("Change", "change", kir.ArrayType(2, kir.TypeU64), []kir.Type{kir.ArrayType(2, kir.TypeU64), kir.TypeU64}, []string{"const-ref", "const-ref"})
	add("Reset", "reset", kir.TypeVoid, nil, nil)
	add("Calls", "calls", kir.TypeU64, nil, nil)
	add("TextBytes", "text_bytes", kir.TypeU64, []kir.Type{kir.TypeString}, []string{"string-view"})
	for _, span := range []struct {
		name, symbol, mode, param string
		length                    uint64
	}{
		{"WordsSpanResult", "words_span_result", "array-span-copy", "array-const-span", 2},
		{"WordsFixedResult", "words_fixed_result", "array-span-fixed-copy", "array-const-span-fixed", 2},
		{"EmptySpanResult", "empty_span_result", "array-span-copy", "", 0},
		{"EmptyFixedResult", "empty_fixed_result", "array-span-fixed-copy", "", 0},
		{"WrongSpanResult", "empty_span_result", "array-span-copy", "", 2},
	} {
		typ := kir.ArrayType(span.length, kir.TypeU64)
		var params []kir.Type
		var modes []string
		if span.param != "" {
			typ = kir.ArrayType(span.length, kir.TypeString)
			params = []kir.Type{typ}
			modes = []string{span.param}
		}
		add(span.name, span.symbol, typ, params, modes)
		functions[len(functions)-1].Contract.ResultPassing = span.mode
		functions[len(functions)-1].Contract.ResultLifetime = "until-copy"
	}
	for _, reference := range []struct {
		name, symbol, mode string
		typ                kir.Type
	}{
		{"TextRef", "text_ref", "string-const-ref", kir.TypeString},
		{"WordsRef", "words_ref", "array-const-ref", kir.ArrayType(2, kir.TypeString)},
		{"IntegerRef", "integer_ref", "const-ref", kir.TypeI64},
	} {
		add(reference.name, reference.symbol, reference.typ, []kir.Type{reference.typ}, []string{reference.mode})
		functions[len(functions)-1].Contract.ResultPassing = "const-ref-copy"
		functions[len(functions)-1].Contract.ResultLifetime = "until-copy"
	}
	add("EchoView", "echo_view", kir.TypeString, []kir.Type{kir.TypeString}, []string{"string-view"})
	functions[len(functions)-1].Contract.ResultPassing = "string-view-copy"
	functions[len(functions)-1].Contract.ResultLifetime = "until-copy"
	add("EmptyBorrowedView", "empty_view", kir.TypeString, nil, nil)
	functions[len(functions)-1].Contract.ResultPassing = "string-view-copy"
	functions[len(functions)-1].Contract.ResultLifetime = "until-copy"
	add("StringBuffer", "string_buffer", kir.TypeU64, []kir.Type{kir.TypeString, kir.TypeU64, kir.TypeString}, []string{"string-buffer", "value", "string-buffer"})
	add("ReverseText", "reverse_text", kir.TypeString, []kir.Type{kir.TypeString}, []string{"string-view"})
	add("AppendText", "append_text", kir.TypeString, []kir.Type{kir.TypeString, kir.TypeString}, []string{"string-value", "string-const-ref"})
	add("SumView", "sum", kir.TypeU64, []kir.Type{kir.ArrayType(2, kir.TypeU64)}, []string{"const-span"})
	add("EmptyView", "sum", kir.TypeU64, []kir.Type{kir.ArrayType(0, kir.TypeU64)}, []string{"const-span"})
	add("RowsView", "rows", kir.TypeU64, []kir.Type{kir.ArrayType(2, kir.ArrayType(2, kir.TypeU64))}, []string{"const-span"})
	add("Narrow", "convert", kir.TypeU32, []kir.Type{kir.TypeU64}, nil)
	functions[len(functions)-1].Contract.TemplateArguments = []kir.Type{kir.TypeU32, kir.TypeU64}
	add("Widen", "convert", kir.TypeU64, []kir.Type{kir.TypeU32}, nil)
	functions[len(functions)-1].Contract.TemplateArguments = []kir.Type{kir.TypeU64, kir.TypeU32}
	add("Maximum", "maximum", kir.TypeI64, []kir.Type{kir.TypeI64, kir.TypeI64}, []string{"const-ref", "const-ref"})
	functions[len(functions)-1].Contract.TemplateArguments = []kir.Type{kir.TypeI64}
	for _, spec := range []struct {
		name, size, reverse string
		count               uint64
	}{
		{"Sequence", "2", "false", 2}, {"ReverseSequence", "2", "true", 2}, {"EmptySequence", "0", "false", 0},
	} {
		add(spec.name, "sequence", kir.ArrayType(spec.count, kir.TypeU64), []kir.Type{kir.TypeU64}, nil)
		functions[len(functions)-1].Contract.TemplateSpecialization = []kir.ForeignTemplateArgument{
			{Kind: "type", Type: kir.TypeU64}, {Kind: "constant", Type: kir.TypeU64, Value: spec.size}, {Kind: "constant", Type: kir.TypeBool, Value: spec.reverse},
		}
	}
	add("MinimumLiteral", "literal", kir.TypeI64, nil, nil)
	functions[len(functions)-1].Contract.TemplateSpecialization = []kir.ForeignTemplateArgument{{Kind: "constant", Type: kir.TypeI64, Value: "-9223372036854775808"}}
	add("MaximumLiteral", "literal", kir.TypeU64, nil, nil)
	functions[len(functions)-1].Contract.TemplateSpecialization = []kir.ForeignTemplateArgument{{Kind: "constant", Type: kir.TypeU64, Value: "18446744073709551615"}}
	rowType := kir.ArrayType(2, kir.ArrayType(2, kir.TypeU64))
	emptyType := kir.ArrayType(0, kir.TypeU64)
	add("CopyRows", "copy_value", rowType, []kir.Type{rowType}, []string{"const-ref"})
	functions[len(functions)-1].Contract.TemplateArguments = []kir.Type{rowType}
	add("CopyEmpty", "copy_value", emptyType, []kir.Type{emptyType}, []string{"const-ref"})
	functions[len(functions)-1].Contract.TemplateSpecialization = []kir.ForeignTemplateArgument{{Kind: "type", Type: emptyType}}
	add("FixedSum", "fixed_sum", kir.TypeU64, []kir.Type{kir.ArrayType(2, kir.TypeU64)}, []string{"const-span-fixed"})
	add("FixedEmpty", "fixed_empty", kir.TypeU64, []kir.Type{emptyType}, []string{"const-span-fixed"})
	add("FixedRows", "fixed_rows", kir.TypeU64, []kir.Type{rowType}, []string{"const-span-fixed"})
	add("CStringBytes", "c_string_bytes", kir.TypeU64, []kir.Type{kir.TypeString}, []string{"c-string"})
	wordsType := kir.ArrayType(2, kir.TypeString)
	wordRowsType := kir.ArrayType(2, wordsType)
	noWordsType := kir.ArrayType(0, kir.TypeString)
	add("JoinWords", "join_words", wordsType, []kir.Type{wordsType, wordsType}, []string{"array-value", "array-const-ref"})
	functions[len(functions)-1].Contract.ResultPassing = "array-value"
	add("SwapWordRows", "swap_word_rows", wordRowsType, []kir.Type{wordRowsType}, []string{"array-const-ref"})
	functions[len(functions)-1].Contract.ResultPassing = "array-value"
	add("EmptyWords", "empty_words", noWordsType, []kir.Type{noWordsType}, []string{"array-value"})
	functions[len(functions)-1].Contract.ResultPassing = "array-value"
	add("CopyText", "copy_value", kir.TypeString, []kir.Type{kir.TypeString}, []string{"string-const-ref"})
	functions[len(functions)-1].Contract.TemplateArguments = []kir.Type{kir.TypeString}
	add("CopyWordRows", "copy_value", wordRowsType, []kir.Type{wordRowsType}, []string{"array-const-ref"})
	functions[len(functions)-1].Contract.ResultPassing = "array-value"
	functions[len(functions)-1].Contract.TemplateSpecialization = []kir.ForeignTemplateArgument{{Kind: "type", Type: wordRowsType}}
	add("CopyNoWords", "copy_value", noWordsType, []kir.Type{noWordsType}, []string{"array-const-ref"})
	functions[len(functions)-1].Contract.ResultPassing = "array-value"
	functions[len(functions)-1].Contract.TemplateArguments = []kir.Type{noWordsType}
	add("TextTypeSize", "type_size", kir.TypeU64, nil, nil)
	functions[len(functions)-1].Contract.TemplateArguments = []kir.Type{kir.TypeString}
	add("WordSpan", "word_span", kir.TypeU64, []kir.Type{wordsType}, []string{"array-const-span"})
	add("WordFixedSpan", "word_fixed_span", kir.TypeU64, []kir.Type{wordsType}, []string{"array-const-span-fixed"})
	add("EmptyWordSpan", "word_span", kir.TypeU64, []kir.Type{noWordsType}, []string{"array-const-span"})
	add("EmptyWordFixedSpan", "empty_word_fixed_span", kir.TypeU64, []kir.Type{noWordsType}, []string{"array-const-span-fixed"})
	add("WordRowSpan", "word_row_span", kir.TypeU64, []kir.Type{wordRowsType}, []string{"array-const-span"})
	byteType := kir.ArrayType(3, kir.TypeU8)
	add("BufferMix", "buffer_mix", kir.TypeU64, []kir.Type{kir.ArrayType(2, kir.TypeU64), kir.TypeU64, byteType}, []string{"const-buffer", "value", "const-buffer"})
	add("EmptyBufferMix", "buffer_mix", kir.TypeU64, []kir.Type{emptyType, kir.TypeU64, byteType}, []string{"const-buffer", "value", "const-buffer"})
	add("ByteBuffer", "byte_buffer", kir.TypeU64, []kir.Type{byteType}, []string{"const-buffer"})
	add("EmptyByteBuffer", "byte_buffer", kir.TypeU64, []kir.Type{kir.ArrayType(0, kir.TypeU8)}, []string{"const-buffer"})
	data, e := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "demo", "functions": functions}}})
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if e = os.WriteFile(path, data, 0600); e != nil {
		t.Fatal(e)
	}
	return path
}
func generateCPPImport(t *testing.T, source string, options sourcecompiler.Options) ([]byte, error) {
	t.Helper()
	options.Frontend = buildFrontend(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	return sourcecompiler.Generate(ctx, options, strings.NewReader(source))
}
func TestCPPFrontendCPPImportRejections(t *testing.T) {
	catalog := cppImportCatalog(t)
	for _, source := range []string{
		`import cpp {Missing} from "demo";function result():int64{return 0;}`,
		`import cpp {Add} from "missing";function result():int64{return 0;}`,
		`import cpp {} from "demo";function result():int64{return 0;}`,
		`import cpp {Add,Add} from "demo";function result():int64{return 0;}`,
		`import cpp {Add as result} from "demo";`,
		`import cpp {Add} from "demo";function Add():int64{return 0;}function result():int64{return 0;}`,
		`import cpp {Add} from "demo";function result():int64{return int64(Add(1));}`,
		`import cpp {Add} from "demo";function result():int64{return int64(Add("bad",2));}`,
		`import cpp {Change} from "demo";function result():int64{Change([uint64(1)],2);return 0;}`,
		`import cpp {SumView} from "demo";function result():int64{SumView([uint64(1)]);return 0;}`,
		`import cpp {TextBytes} from "demo";function result():int64{TextBytes(1);return 0;}`,
		`import cpp {ReverseText} from "demo";function result():int64{return ReverseText("x");}`,
		`declare cpp "demo" "Add" "{}" function Add():int64;function result():int64{return 0;}`,
	} {
		data, e := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
		if e == nil || len(data) != 0 {
			t.Fatalf("invalid import accepted: %s", source)
		}
	}
	if data, e := generateCPPImport(t, cppImportSource, sourcecompiler.Options{Emit: "kir"}); e == nil || len(data) != 0 {
		t.Fatal("import without catalog accepted")
	}
}
func TestCPPFrontendCPPImportLibrary(t *testing.T) {
	data, e := generateCPPImport(t, `import cpp {Add} from "demo";export function Apply(x:uint64):uint64{return Add(x,1);}`, sourcecompiler.Options{Emit: "cpp", Library: "api", CPPBindings: cppImportCatalog(t)})
	if e != nil || !strings.Contains(string(data), "import_demo::add") {
		t.Fatalf("library import: %v", e)
	}
}
func checkCPPImportFixture(t *testing.T) {
	t.Helper()
	// The package gate checks the compiler before compilation. Check the native
	// fixture separately before building any imported-library test executable.
	check := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", "testdata/cpp_import.cpp", "--", "-std=c++20", "-Itestdata")
	checked, e := check.Output()
	if e != nil {
		t.Fatalf("native fixture Koichiro: %v %s", e, checked)
	}
	var report struct {
		Findings []json.RawMessage `json:"findings"`
	}
	if e = json.Unmarshal(checked, &report); e != nil || report.Findings == nil || len(report.Findings) != 0 {
		t.Fatalf("native fixture findings: %s", checked)
	}
}
func TestCPPFrontendCPPImportDifferential(t *testing.T) {
	checkCPPImportFixture(t)
	data, e := generateCPPImport(t, cppImportSource, sourcecompiler.Options{Emit: "kir", CPPBindings: cppImportCatalog(t)})
	if e != nil {
		t.Fatal(e)
	}
	m, e := kir.Decode(data)
	if e != nil {
		t.Fatal(e)
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing Evaluate")
	}
	cpp, e := kir.EmitCPP(m)
	if e != nil {
		t.Fatal(e)
	}
	cpp = append(cpp, []byte("\n#include <iostream>\nint main(){std::int64_t x;while(std::cin>>x)std::cout<<"+symbol+"(x)<<'\\n';}\n")...)
	dir := t.TempDir()
	path := filepath.Join(dir, "program.cpp")
	if e = os.WriteFile(path, cpp, 0600); e != nil {
		t.Fatal(e)
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		original := [2]uint64{uint64(x), 3}
		changed := original
		changed[0] += 1 + 2
		viewed := original[0] + original[1] + changed[0] + changed[1]
		text := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef" + strconv.FormatUint(uint64(x), 10) + "\x00\xff"
		var bytes uint64
		for i := 0; i < len(text); i++ {
			bytes += uint64(text[i])
		}
		var checksum uint64
		for i := 0; i < len(text); i++ {
			checksum += uint64(text[len(text)-1-i]) * uint64(i+1)
		}
		doubled := text + text
		for i := 0; i < len(doubled); i++ {
			checksum += uint64(doubled[i]) * uint64(i+1)
		}
		maximum := x
		if maximum < -10 {
			maximum = -10
		}
		sequence := [2]uint64{uint64(x), uint64(x) + 1}
		fixed := viewed + 1 + original[0] + original[1]
		ctext := strings.ReplaceAll(text, "\x00", "")
		var cbytes uint64
		for i := 0; i < len(ctext); i++ {
			cbytes += uint64(ctext[i])
		}
		joined := [2]string{text + "a\x00z" + "!", "a\x00z" + text}
		var wordSum uint64
		for _, word := range joined {
			for i := 0; i < len(word); i++ {
				wordSum += uint64(word[i])
			}
		}
		var templateSum uint64
		for _, word := range []string{text + "!", joined[0]} {
			for i := 0; i < len(word); i++ {
				templateSum += uint64(word[i])
			}
		}
		var spanWords uint64
		for _, word := range []string{text, "a\x00z"} {
			for i := 0; i < len(word); i++ {
				spanWords += uint64(word[i])
			}
		}
		spanRows := spanWords + wordSum
		byteSum := uint64(255) + uint64(uint8(uint64(x)))
		mixed := original[0] + original[1] + 7 + byteSum
		emptyMixed := uint64(9) + byteSum
		stringSum := bytes + 7 + 97 + 255
		viewSum := bytes + 33
		referenceSum := uint64(x) + bytes + 33 + bytes + 63 + 97 + 122
		spanResultSum := 2*(bytes+97+122) + 33 + 63
		fmt.Fprintln(&want, int64(changed[0]+changed[1]+4+viewed+bytes+checksum+uint64(uint32(uint64(x)))+uint64(maximum)+2*sequence[0]+2*sequence[1]+fixed+cbytes+wordSum+templateSum+spanWords+spanRows+mixed+emptyMixed+byteSum+stringSum+viewSum+referenceSum+spanResultSum))
	}
	for _, mode := range []string{"O0", "O2", "asan", "lsan", "valgrind"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "lsan" {
				requireLSanRuntime(t)
			}
			binary := filepath.Join(dir, mode)
			flags := []string{"-std=c++20", "-Itestdata", "-fno-pie", "-no-pie", "-gdwarf-4", path, "testdata/cpp_import.cpp", "-o", binary}
			switch mode {
			case "O0", "O2":
				flags = append(flags, "-"+mode, "-fsanitize=undefined", "-fno-sanitize-recover=all")
			case "asan":
				flags = append(flags, "-O1", "-fsanitize=address,undefined")
			case "lsan":
				flags = append(flags, "-O1", "-fsanitize=leak")
			default:
				flags = append(flags, "-O1")
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			if out, e := exec.CommandContext(ctx, "clang++", flags...).CombinedOutput(); e != nil {
				t.Fatalf("native build: %v %s", e, out)
			}
			command := exec.CommandContext(ctx, binary)
			if mode == "valgrind" {
				command = exec.CommandContext(ctx, "valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary)
			}
			command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23")
			command.Stdin = strings.NewReader(input.String())
			out, e := command.CombinedOutput()
			if e != nil || string(out) != want.String() {
				t.Fatalf("native comparison: %v %s", e, out)
			}
		})
	}
	t.Log("203 inputs compared with handwritten Go in the executed native modes; see per-mode pass/skip results")
}
