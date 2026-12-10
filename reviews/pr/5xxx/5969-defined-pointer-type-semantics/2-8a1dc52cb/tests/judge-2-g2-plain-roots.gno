/* Run: from a gno checkout, once at gnolang/gno#5969 head 8a1dc52cb and once at merge base b58faede2:
go build -o /tmp/gno ./gnovm/cmd/gno
/tmp/gno run judge-2-g2-plain-roots.gno
Valid Go (go run prints the same lines); no defined pointer type anywhere.
Every line must be identical at the head and at the merge base.
*/
package main

type Stringer interface{ String() string }

type Inner struct{ F int }

func (Inner) VM() string  { return "Inner.VM" }
func (*Inner) PM() string { return "Inner.PM" }

type IFace interface{ IM() string }

type impl struct{}

func (impl) IM() string { return "impl.IM" }

type Mid struct {
	Inner
	G int
}

func (Mid) MidM() string { return "Mid.MidM" }

type PMid struct {
	*Inner
	H int
}

type WithIface struct{ IFace }

// Inner reached twice at depth 2 (via Mid and via PMid): F, VM, PM ambiguous.
type Outer struct {
	Mid
	*PMid
	K int
}

// Field VM at depth 0 shadows method VM at depth 2.
type Shadow struct {
	Mid
	VM func() string
}

// Defined struct type: Mid's declared methods drop, promoted ones stay.
type DS Mid

type MyInt int

func (MyInt) VM() string { return "MyInt.VM" }

type Named struct{ N int }

func (Named) String() string { return "Named!" }

type Wrap struct{ Named }

type EErr struct{}

func (*EErr) Error() string { return "EErr!" }

type WE struct{ *EErr }

type VMer interface{ VM() string }
type PMer interface{ PM() string }
type MidMer interface{ MidM() string }

func probe(tag string, e any) {
	_, v := e.(VMer)
	_, p := e.(PMer)
	_, mm := e.(MidMer)
	_, i := e.(IFace)
	_, s := e.(Stringer)
	_, er := e.(error)
	k := "none"
	switch e.(type) {
	case VMer:
		k = "VMer"
	case PMer:
		k = "PMer"
	case IFace:
		k = "IFace"
	}
	println(tag, v, p, mm, i, s, er, k)
}

func main() {
	in := Inner{F: 1}
	m := Mid{Inner: in, G: 2}
	pm := PMid{Inner: &Inner{F: 3}, H: 4}
	o := Outer{Mid: m, PMid: &pm, K: 5}
	w := WithIface{IFace: impl{}}
	sh := Shadow{Mid: m, VM: func() string { return "field VM" }}
	ds := DS(m)

	println(m.F, m.VM(), m.PM(), m.MidM(), m.G)
	println(pm.F, pm.VM(), pm.PM(), pm.H)
	println(o.K, o.G, o.H, o.MidM(), o.Mid.F, o.PMid.F)
	println(w.IM())
	println(sh.VM(), sh.Mid.VM())
	println(ds.F, ds.VM(), ds.G)

	probe("Inner", in)
	probe("*Inner", &in)
	probe("Mid", m)
	probe("*Mid", &m)
	probe("PMid", pm)
	probe("*PMid", &pm)
	probe("Outer", o)
	probe("*Outer", &o)
	probe("WithIface", w)
	probe("Shadow", sh)
	probe("DS", ds)
	probe("*DS", &ds)
	probe("MyInt", MyInt(1))
	probe("*MyInt", new(MyInt))
	probe("Wrap", Wrap{})
	probe("WE", WE{&EErr{}})

	var s1 Stringer = Wrap{Named{1}}
	var s2 Stringer = &Wrap{Named{2}}
	println(s1.String(), s2.String(), Named{3}.String())
	var err error = WE{&EErr{}}
	println(err.Error())
}
