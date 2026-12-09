package datasystem

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// 文本类常见治理算子:街镇/性别/手机号规范化,以及清洗、大小写统一。
// 全部是纯函数,新增只需在 textOperators 里加一条。

var (
	mobilePattern = regexp.MustCompile(`^1[3-9][0-9]{9}$`)
	idDigits      = regexp.MustCompile(`[0-9]+`)
	idCardPattern = regexp.MustCompile(`^[0-9]{17}[0-9X]$`)
)

// 身份证号第 18 位校验位:加权求和后取模 11,再查这张表。
var idCardWeights = []int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
var idCardCheckCodes = []byte{'1', '0', 'X', '9', '8', '7', '6', '5', '4', '3', '2'}

// textOperators 返回文本类算子,由 buildOperators 并入注册表。
func textOperators() []OperatorDef {
	return []OperatorDef{
		{
			ID:      "normalize_street",
			Name:    "街镇规范",
			Summary: "把闵行区 14 个街镇的各种写法统一成标准全称:4 个街道、9 个镇,以及开发区管委会。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "街镇"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "标准街镇"}},
			// 样例覆盖全部 14 个街镇,预览一屏能看全,别漏。
			Samples: []map[string]string{
				{"value": "江川路"},
				{"value": "古美路"},
				{"value": "新虹"},
				{"value": "浦锦"},
				{"value": "莘庄"},
				{"value": "七宝"},
				{"value": "颛桥"},
				{"value": "华漕"},
				{"value": "虹桥"},
				{"value": "梅陇"},
				{"value": "吴泾"},
				{"value": "马桥"},
				{"value": "浦江"},
				{"value": "莘庄工业区"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				return map[string]string{"value": normalizeStreet(inputs["value"])}, nil
			},
		},
		{
			ID:      "normalize_gender",
			Name:    "性别规范",
			Summary: "把 male/man/男性/1 之类的写法统一成「男」「女」,识别不了的一律「未知」。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "性别"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "性别"}},
			Samples: []map[string]string{
				{"value": "man"},
				{"value": "男性"},
				{"value": "F"},
				{"value": "不详"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				return map[string]string{"value": normalizeGender(inputs["value"])}, nil
			},
		},
		{
			ID:      "normalize_mobile",
			Name:    "手机号规范",
			Summary: "去掉空格、横线和 +86,只留 11 位号码;位数不对会报错。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "手机号"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "手机号"}},
			Samples: []map[string]string{
				{"value": "+86 138-0013-8000"},
				{"value": "138 0013 8000"},
				{"value": "12345"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				phone, err := normalizeMobile(inputs["value"])
				if err != nil {
					return nil, err
				}
				return map[string]string{"value": phone}, nil
			},
		},
		{
			ID:      "normalize_id_card",
			Name:    "身份证号规范",
			Summary: "去掉空格与横线、小写 x 转大写,校验 18 位与校验位;15 位旧号会补全成 18 位。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "身份证号"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "身份证号"}},
			Samples: []map[string]string{
				{"value": "11010519491231002X"},
				{"value": "110105 19491231 002x"},
				{"value": "110105491231002"},
				{"value": "110105194912310021"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				card, err := normalizeIDCard(inputs["value"])
				if err != nil {
					return nil, err
				}
				return map[string]string{"value": card}, nil
			},
		},
		{
			ID:      "extract_digits",
			Name:    "提取数字",
			Summary: "丢掉文字和符号,只保留数字;全角数字会先转成半角。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "文本"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "数字"}},
			Samples: []map[string]string{
				{"value": "编号：A-2024-001"},
				{"value": "电话13800138000"},
				{"value": "１２３"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				return map[string]string{"value": extractDigits(inputs["value"])}, nil
			},
		},
		{
			ID:      "normalize_text",
			Name:    "通用清洗",
			Summary: "一次做完全角转半角、去掉不可见字符（零宽、控制符）和所有空白。编码、地址、姓名这类脏字段用它一个就够；标点保留，需要连标点一起去掉再用「去除脏字符」。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "文本"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "文本"}},
			Samples: []map[string]string{
				{"value": " B204 "},
				{"value": "江川路街道兰坪路２８ 号"},
				{"value": "张\u200b三\u3000"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				return map[string]string{"value": normalizeText(inputs["value"])}, nil
			},
		},
		{
			ID:      "normalize_area",
			Name:    "面积规范",
			Summary: "从「122 ㎡」「76平方米」「99.5 平米」里取出数值,单位统一按平方米;保留小数,千分位与空格自动去掉。",
			Type:    "number",
			Inputs:  []OperatorSlot{{Key: "value", Label: "面积"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "平方米"}},
			Samples: []map[string]string{
				{"value": "122 ㎡"},
				{"value": "76平方米"},
				{"value": "1,024.5 平米"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				number, err := normalizeNumberUnit(inputs["value"], []string{"平方米", "平方公尺", "平米", "㎡", "m²", "m2"}, nil)
				if err != nil {
					return nil, fmt.Errorf("面积「%s」不是有效数值", inputs["value"])
				}
				return map[string]string{"value": number}, nil
			},
		},
		{
			ID:      "normalize_count",
			Name:    "数量规范",
			Summary: "从「120 人」「38名」「1,234 个」里取出数值,去掉千分位和量词,保留小数。",
			Type:    "number",
			Inputs:  []OperatorSlot{{Key: "value", Label: "数量"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "数值"}},
			Samples: []map[string]string{
				{"value": "120 人"},
				{"value": "38名"},
				{"value": "1,234 个"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				number, err := normalizeNumberUnit(inputs["value"], []string{"人", "名", "户", "个", "台", "套", "间", "件", "条", "只"}, nil)
				if err != nil {
					return nil, fmt.Errorf("数量「%s」不是有效数值", inputs["value"])
				}
				return map[string]string{"value": number}, nil
			},
		},
		{
			ID:      "normalize_money",
			Name:    "金额规范",
			Summary: "从「￥1,234.50」「1200元」「3.5万元」里取出以元为单位的数值,万/亿自动换算,保留小数。",
			Type:    "number",
			Inputs:  []OperatorSlot{{Key: "value", Label: "金额"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "元"}},
			Samples: []map[string]string{
				{"value": "￥1,234.50"},
				{"value": "1200 元"},
				{"value": "3.5万元"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				number, err := normalizeNumberUnit(
					inputs["value"],
					[]string{"人民币", "亿元", "万元", "亿", "万", "元"},
					map[string]float64{"亿元": 1e8, "亿": 1e8, "万元": 1e4, "万": 1e4},
				)
				if err != nil {
					return nil, fmt.Errorf("金额「%s」不是有效数值", inputs["value"])
				}
				return map[string]string{"value": number}, nil
			},
		},
		{
			ID:      "normalize_width",
			Name:    "全半角统一",
			Summary: "把全角字母、数字、标点和全角空格转成半角;其他的原样保留。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "文本"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "文本"}},
			Samples: []map[string]string{
				{"value": "ＡＢＣ１２３"},
				{"value": "张三　李四"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				return map[string]string{"value": normalizeWidth(inputs["value"])}, nil
			},
		},
		{
			ID:      "collapse_space",
			Name:    "合并空白",
			Summary: "把连续的空格、制表符折成一个空格,并去掉首尾空白。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "文本"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "文本"}},
			Samples: []map[string]string{
				{"value": " 张三   李四 "},
				{"value": "A\tB　C"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				return map[string]string{"value": strings.Join(strings.Fields(normalizeWidth(inputs["value"])), " ")}, nil
			},
		},
		{
			ID:      "upper_text",
			Name:    "统一大写",
			Summary: "把文本里的小写字母转成大写,用于编码、证件号这类不区分大小写的字段。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "文本"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "文本"}},
			Samples: []map[string]string{
				{"value": "a-001x"},
				{"value": "张三"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				return map[string]string{"value": strings.ToUpper(strings.TrimSpace(inputs["value"]))}, nil
			},
		},
		{
			ID:      "lower_text",
			Name:    "统一小写",
			Summary: "把文本里的大写字母转成小写,用于邮箱、账号这类字段。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "文本"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "文本"}},
			Samples: []map[string]string{
				{"value": "Zhang.San@Example.COM"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				return map[string]string{"value": strings.ToLower(strings.TrimSpace(inputs["value"]))}, nil
			},
		},
	}
}

// minhangStreets 是闵行区 14 个街镇的标准全称与常见简称。
// 4 个街道 + 9 个镇 + 莘庄工业区(管理机构叫开发区管委会,不是镇或街道)。
// 每个标准名本身也作为别名,规范化时按「去掉街道/镇/工业区后缀」后的核心词匹配。
var minhangStreets = []struct {
	Name    string
	Aliases []string
}{
	{"江川路街道", []string{"江川路", "江川", "江川路街道办"}},
	{"古美路街道", []string{"古美", "古美路", "古美街道"}},
	{"新虹街道", []string{"新虹"}},
	{"浦锦街道", []string{"浦锦", "浦锦街道办"}},
	{"莘庄镇", []string{"莘庄"}},
	{"七宝镇", []string{"七宝"}},
	{"颛桥镇", []string{"颛桥"}},
	{"华漕镇", []string{"华漕"}},
	{"虹桥镇", []string{"虹桥"}},
	{"梅陇镇", []string{"梅陇"}},
	{"吴泾镇", []string{"吴泾"}},
	{"马桥镇", []string{"马桥"}},
	{"浦江镇", []string{"浦江"}},
	// 莘庄工业区是开发区,管理机构统称「开发区管委会」。
	{"开发区管委会", []string{
		"莘庄工业区", "莘庄工业", "莘工", "莘庄工业区管委会",
		"工业区管委会", "开发区", "工业区",
	}},
}

var streetSuffixes = []string{"街道办事处", "街道办", "街道", "镇", "工业区"}

// 常见的行政区前缀,比对前先剥掉,「上海市闵行区浦锦街道」也能认出来。
var streetPrefixes = []string{"上海市", "上海", "闵行区", "闵行"}

// normalizeStreet 把街镇写法统一成闵行区标准全称;认不出来的原样返回,不打断导入。
func normalizeStreet(value string) string {
	text := strings.ReplaceAll(normalizeWidth(strings.TrimSpace(value)), " ", "")
	if text == "" {
		return ""
	}
	for _, prefix := range streetPrefixes {
		text = strings.TrimPrefix(text, prefix)
	}
	// 先按原样精确匹配:这样「莘庄工业区」不会被去掉「工业区」后缀误当成莘庄镇。
	if name, ok := matchStreet(text); ok {
		return name
	}
	core := text
	for _, suffix := range streetSuffixes {
		core = strings.TrimSuffix(core, suffix)
	}
	if name, ok := matchStreet(core); ok {
		return name
	}
	return text
}

func matchStreet(text string) (string, bool) {
	for _, street := range minhangStreets {
		if street.Name == text {
			return street.Name, true
		}
		if slices.Contains(street.Aliases, text) {
			return street.Name, true
		}
	}
	return "", false
}

// normalizeGender 把各种性别写法统一成 男/女/未知;空值保持为空。
func normalizeGender(value string) string {
	text := strings.ToLower(strings.TrimSpace(normalizeWidth(value)))
	if text == "" {
		return ""
	}
	switch text {
	case "男", "男性", "男孩", "男生", "先生", "m", "male", "man", "boy", "1":
		return "男"
	case "女", "女性", "女孩", "女生", "女士", "小姐", "f", "female", "woman", "girl", "0", "2":
		return "女"
	}
	return "未知"
}

// normalizeMobile 去掉手机号里的空格、横线、括号和 86 前缀,校验 11 位号码。
func normalizeMobile(value string) (string, error) {
	var b strings.Builder
	for _, r := range normalizeWidth(value) {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
			continue
		}
	}
	digits := b.String()
	if digits == "" {
		return "", nil
	}
	if len(digits) == 13 && strings.HasPrefix(digits, "86") {
		digits = digits[2:]
	}
	if !mobilePattern.MatchString(digits) {
		return "", fmt.Errorf("手机号格式不正确（需 11 位且以 1 开头）")
	}
	return digits, nil
}

// extractDigits 只保留数字,全角先转半角。
func extractDigits(value string) string {
	return strings.Join(idDigits.FindAllString(normalizeWidth(value), -1), "")
}

// normalizeIDCard 清洗并校验身份证号:15 位旧号补全成 18 位,18 位校验校验位。
func normalizeIDCard(value string) (string, error) {
	text := strings.TrimSpace(normalizeWidth(value))
	text = strings.NewReplacer(" ", "", "\t", "", "-", "", "x", "X").Replace(text)
	if text == "" {
		return "", nil
	}
	if len(text) == 15 && idDigits.FindString(text) == text {
		// 15 位旧号无校验位,第 7 位起是生日,补上「19」开头即为 17 位。
		text = text[:6] + "19" + text[6:]
		text += string(idCardCheckCodes[idCardWeightSum(text)])
	}
	if len(text) != 18 {
		return "", fmt.Errorf("身份证号应为 18 位（15 位旧号会自动补全）")
	}
	if !idCardPattern.MatchString(text) {
		return "", fmt.Errorf("身份证号不正确（需 18 位且校验位正确）")
	}
	if sum := idCardWeightSum(text); text[17] != idCardCheckCodes[sum] {
		return "", fmt.Errorf("身份证号不正确（需 18 位且校验位正确）")
	}
	return text, nil
}

// idCardWeightSum 对前 17 位加权求和后取模 11,结果是校验位在 idCardCheckCodes 里的下标。
func idCardWeightSum(text string) int {
	sum := 0
	for index, weight := range idCardWeights {
		sum += int(text[index]-'0') * weight
	}
	return sum % len(idCardCheckCodes)
}

// normalizeNumberUnit 取出「数值+单位」里的数值;乘数用于万/亿这类换算。
func normalizeNumberUnit(value string, units []string, multipliers map[string]float64) (string, error) {
	text := strings.TrimSpace(normalizeWidth(value))
	for _, symbol := range []string{"￥", "¥", ","} {
		text = strings.ReplaceAll(text, symbol, "")
	}
	text = strings.TrimSpace(text)
	unit := ""
	for _, item := range units {
		if strings.HasSuffix(text, item) {
			unit = item
			text = strings.TrimSpace(strings.TrimSuffix(text, item))
			break
		}
	}
	number, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return "", err
	}
	if multiplier, ok := multipliers[unit]; ok {
		number *= multiplier
	}
	return strconv.FormatFloat(number, 'f', -1, 64), nil
}

// normalizeText 是给脏文本用的打包算子:全角转半角、去掉不可见字符(零宽/控制符)和所有空白。
// 标点保留 —— 编码里的「-」和地址里的「号」都还要用;要连标点一起去掉的用 cleanText。
func normalizeText(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for _, r := range normalizeWidth(value) {
		// 空白与不可见字符(零宽空格/连接符、BOM)一律丢掉;可见标点保留。
		switch r {
		case '\u200b', '\u200c', '\u200d', '\ufeff':
			continue
		}
		// 空格、控制符、零宽字符,以及 ㎡ / ¥ 这类符号(脏单位)都丢掉;字母数字与标点保留。
		if unicode.IsSpace(r) || unicode.IsControl(r) || unicode.IsSymbol(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// normalizeWidth 把全角 ASCII(！~)与全角空格转成半角,其余字符不动。
func normalizeWidth(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for _, r := range value {
		switch {
		case r == '　':
			b.WriteRune(' ')
		case r >= '！' && r <= '～':
			b.WriteRune(r - 0xFEE0)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
