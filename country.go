package main

// Country from the call sign, using the ITU allocation of call sign series
// (ITU Radio Regulations, Appendix 42). This is the country that issued the
// licence, not the DXCC entity: KH6 (Hawaii) and KP4 (Puerto Rico) show as
// United States. British overseas territories are the exception: they hand
// out their own call signs from the UK's VP, VQ, ZB-ZD and ZF series, so they
// are named on their own (territoryTable). The grid square is used only to
// place the station on the map.

import "strings"

const ituTable = `1A -- Sovereign Military Order of Malta
2 GB United Kingdom
3A MC Monaco
3B MU Mauritius
3C GQ Equatorial Guinea
3D0-3D9 FJ Fiji
3DA-3DM SZ Eswatini
3DN-3DZ FJ Fiji
3E-3F PA Panama
3G CL Chile
3H-3U CN China
3V TN Tunisia
3W VN Vietnam
3X GN Guinea
3Y NO Norway
3Z PL Poland
4A-4C MX Mexico
4D-4I PH Philippines
4J-4K AZ Azerbaijan
4L GE Georgia
4M VE Venezuela
4O ME Montenegro
4P-4S LK Sri Lanka
4T PE Peru
4U UN United Nations
4V HT Haiti
4W TL Timor-Leste
4X IL Israel
4Z IL Israel
5A LY Libya
5B CY Cyprus
5C-5G MA Morocco
5H-5I TZ Tanzania
5J-5K CO Colombia
5L-5M LR Liberia
5N-5O NG Nigeria
5P-5Q DK Denmark
5R-5S MG Madagascar
5T MR Mauritania
5U NE Niger
5V TG Togo
5W WS Samoa
5X UG Uganda
5Y-5Z KE Kenya
6A-6B EG Egypt
6C SY Syria
6D-6J MX Mexico
6K-6N KR South Korea
6O SO Somalia
6P-6S PK Pakistan
6T-6U SD Sudan
6V-6W SN Senegal
6X MG Madagascar
6Y JM Jamaica
6Z LR Liberia
7A-7I ID Indonesia
7J-7N JP Japan
7O YE Yemen
7P LS Lesotho
7Q MW Malawi
7R DZ Algeria
7S SE Sweden
7T-7Y DZ Algeria
7Z SA Saudi Arabia
8A-8I ID Indonesia
8J-8N JP Japan
8O BW Botswana
8P BB Barbados
8Q MV Maldives
8R GY Guyana
8S SE Sweden
8T-8Y IN India
8Z SA Saudi Arabia
9A HR Croatia
9B-9D IR Iran
9E-9F ET Ethiopia
9G GH Ghana
9H MT Malta
9I-9J ZM Zambia
9K KW Kuwait
9L SL Sierra Leone
9M MY Malaysia
9N NP Nepal
9O-9T CD DR Congo
9U BI Burundi
9V SG Singapore
9W MY Malaysia
9X RW Rwanda
9Y-9Z TT Trinidad and Tobago
A2 BW Botswana
A3 TO Tonga
A4 OM Oman
A5 BT Bhutan
A6 AE United Arab Emirates
A7 QA Qatar
A8 LR Liberia
A9 BH Bahrain
AA-AL US United States
AM-AO ES Spain
AP-AS PK Pakistan
AT-AW IN India
AX AU Australia
AY-AZ AR Argentina
B CN China
C2 NR Nauru
C3 AD Andorra
C4 CY Cyprus
C5 GM Gambia
C6 BS Bahamas
C8-C9 MZ Mozambique
CA-CE CL Chile
CF-CK CA Canada
CL-CM CU Cuba
CN MA Morocco
CO CU Cuba
CP BO Bolivia
CQ-CU PT Portugal
CV-CX UY Uruguay
CY-CZ CA Canada
D2-D3 AO Angola
D4 CV Cape Verde
D5 LR Liberia
D6 KM Comoros
D7-D9 KR South Korea
DA-DR DE Germany
DS-DT KR South Korea
DU-DZ PH Philippines
E2 TH Thailand
E3 ER Eritrea
E4 PS Palestine
E5 CK Cook Islands
E6 NU Niue
E7 BA Bosnia and Herzegovina
EA-EH ES Spain
EI-EJ IE Ireland
EK AM Armenia
EL LR Liberia
EM-EO UA Ukraine
EP-EQ IR Iran
ER MD Moldova
ES EE Estonia
ET ET Ethiopia
EU-EW BY Belarus
EX KG Kyrgyzstan
EY TJ Tajikistan
EZ TM Turkmenistan
F FR France
G GB United Kingdom
H2 CY Cyprus
H3 PA Panama
H4 SB Solomon Islands
H6-H7 NI Nicaragua
H8-H9 PA Panama
HA HU Hungary
HB CH Switzerland
HC-HD EC Ecuador
HE CH Switzerland
HF PL Poland
HG HU Hungary
HH HT Haiti
HI DO Dominican Republic
HJ-HK CO Colombia
HL KR South Korea
HM KP North Korea
HN IQ Iraq
HO-HP PA Panama
HQ-HR HN Honduras
HS TH Thailand
HT NI Nicaragua
HU SV El Salvador
HV VA Vatican
HW-HY FR France
HZ SA Saudi Arabia
I IT Italy
J2 DJ Djibouti
J3 GD Grenada
J4 GR Greece
J5 GW Guinea-Bissau
J6 LC Saint Lucia
J7 DM Dominica
J8 VC Saint Vincent and the Grenadines
JA-JS JP Japan
JT-JV MN Mongolia
JW-JX NO Norway
JY JO Jordan
JZ ID Indonesia
K US United States
L2-L9 AR Argentina
LA-LN NO Norway
LO-LW AR Argentina
LX LU Luxembourg
LY LT Lithuania
LZ BG Bulgaria
M GB United Kingdom
N US United States
OA-OC PE Peru
OD LB Lebanon
OE AT Austria
OF-OJ FI Finland
OK-OL CZ Czechia
OM SK Slovakia
ON-OT BE Belgium
OU-OZ DK Denmark
P2 PG Papua New Guinea
P3 CY Cyprus
P4 AW Aruba
P5-P9 KP North Korea
PA-PI NL Netherlands
PJ BQ Caribbean Netherlands
PK-PO ID Indonesia
PP-PY BR Brazil
PZ SR Suriname
R RU Russia
S2-S3 BD Bangladesh
S5 SI Slovenia
S6 SG Singapore
S7 SC Seychelles
S8 ZA South Africa
S9 ST São Tomé and Príncipe
SA-SM SE Sweden
SN-SR PL Poland
SSA-SSM EG Egypt
SSN-STZ SD Sudan
SU EG Egypt
SV-SZ GR Greece
T2 TV Tuvalu
T3 KI Kiribati
T4 CU Cuba
T5 SO Somalia
T6 AF Afghanistan
T7 SM San Marino
T8 PW Palau
TA-TC TR Turkey
TD GT Guatemala
TE CR Costa Rica
TF IS Iceland
TG GT Guatemala
TH FR France
TI CR Costa Rica
TJ CM Cameroon
TK FR France
TL CF Central African Republic
TM FR France
TN CG Congo
TO-TQ FR France
TR GA Gabon
TS TN Tunisia
TT TD Chad
TU CI Côte d'Ivoire
TV-TX FR France
TY BJ Benin
TZ ML Mali
UA-UI RU Russia
UJ-UM UZ Uzbekistan
UN-UQ KZ Kazakhstan
UR-UZ UA Ukraine
V2 AG Antigua and Barbuda
V3 BZ Belize
V4 KN Saint Kitts and Nevis
V5 NA Namibia
V6 FM Micronesia
V7 MH Marshall Islands
V8 BN Brunei
VA-VG CA Canada
VH-VN AU Australia
VO CA Canada
VP-VQ GB United Kingdom
VR HK Hong Kong
VS GB United Kingdom
VT-VW IN India
VX-VY CA Canada
VZ AU Australia
W US United States
XA-XI MX Mexico
XJ-XO CA Canada
XP DK Denmark
XQ-XR CL Chile
XS CN China
XT BF Burkina Faso
XU KH Cambodia
XV VN Vietnam
XW LA Laos
XX MO Macao
XY-XZ MM Myanmar
Y2-Y9 DE Germany
YA AF Afghanistan
YB-YH ID Indonesia
YI IQ Iraq
YJ VU Vanuatu
YK SY Syria
YL LV Latvia
YM TR Turkey
YN NI Nicaragua
YO-YR RO Romania
YS SV El Salvador
YT-YU RS Serbia
YV-YY VE Venezuela
YZ RS Serbia
Z2 ZW Zimbabwe
Z3 MK North Macedonia
Z6 XK Kosovo
Z8 SS South Sudan
ZA AL Albania
ZB-ZJ GB United Kingdom
ZK-ZM NZ New Zealand
ZN-ZO GB United Kingdom
ZP PY Paraguay
ZQ GB United Kingdom
ZR-ZU ZA South Africa
ZV-ZZ BR Brazil`

// territoryTable: British overseas territories that issue their own call
// signs, checked before ituTable.
const territoryTable = `VP2E AI Anguilla
VP2M MS Montserrat
VP2V VG British Virgin Islands
VP5 TC Turks and Caicos Islands
VP6 PN Pitcairn Islands
VP8 FK Falkland Islands
VP9 BM Bermuda
VQ9 IO British Indian Ocean Territory
ZB2 GI Gibraltar
ZD7 SH Saint Helena
ZD8 SH Ascension Island
ZD9 SH Tristan da Cunha
ZF KY Cayman Islands`

type ituRange struct{ lo, hi, code, name string }

var territoryRanges = parseRanges(territoryTable)

var ituRanges = parseRanges(ituTable)

func parseRanges(table string) (r []ituRange) {
	for _, l := range strings.Split(table, "\n") {
		k, rest, _ := strings.Cut(l, " ")
		code, name, _ := strings.Cut(rest, " ")
		if code == "--" { // no flag
			code = ""
		}
		lo, hi, ok := strings.Cut(k, "-")
		if !ok {
			hi = lo
		}
		r = append(r, ituRange{lo, hi, code, name})
	}
	return
}

// prefixPart picks the part of a call that says where it is licensed:
// VP2E/W1XYZ → VP2E, W1XYZ/P → W1XYZ, DL1ABC/OE → OE.
func prefixPart(call string) string {
	a, b, ok := strings.Cut(call, "/")
	if !ok {
		return call
	}
	b, _, _ = strings.Cut(b, "/")
	if len(a) <= 4 && len(a) < len(b) {
		return a
	}
	switch b {
	case "P", "M", "MM", "AM", "QRP", "LH":
		return a
	}
	if usCallArea(a, b) {
		return a // W1AW/9WI, W1AW/7NV: US call area and state, not 9W or 7N
	}
	if len(b) >= 2 && len(b) <= 4 {
		return b
	}
	return a // W1AW/4 and the like: same country
}

// usCallArea: a US call with a call-area digit and a state, such as the
// W1AW/9WI special event stations.
func usCallArea(call, suffix string) bool {
	if len(suffix) < 2 || len(suffix) > 3 || suffix[0] < '0' || suffix[0] > '9' {
		return false
	}
	for _, c := range suffix[1:] {
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	name, _ := lookupIn(ituRanges, call)
	return name == "United States"
}

// countryOf names the country that issued a call sign.
func countryOf(call string) string { name, _ := lookupCountry(call); return name }

// lookupCountry gives the country's name and its ISO 3166 two-letter code
// ("" when it has none, such as the United Nations' 4U).
func lookupCountry(call string) (name, code string) {
	p := prefixPart(strings.ToUpper(call))
	if name, code := lookupIn(territoryRanges, p); name != "" {
		return name, code
	}
	return lookupIn(ituRanges, p)
}

// lookupIn finds the longest prefix of p (up to 4 characters) in ranges.
func lookupIn(ranges []ituRange, p string) (name, code string) {
	for n := 4; n >= 1; n-- {
		if len(p) < n {
			continue
		}
		key := p[:n]
		for _, r := range ranges {
			if len(r.lo) == n && key >= r.lo && key <= r.hi {
				return r.name, r.code
			}
		}
	}
	return "", ""
}
