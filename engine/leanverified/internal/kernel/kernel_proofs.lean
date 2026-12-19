/-
Proofs of the contracts of package kernel.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import engine.leanverified.internal.kernel.kernel_gen

open Go2Lean Std.WP

namespace engine.leanverified.internal.kernel

-- =========================================================================
-- Reusable pure lemmas (zero axioms, zero sorry)
-- =========================================================================

private theorem list_lex_lt_trans :
    ∀ {a b c : List UInt8},
      List.Lex (· < ·) a b → List.Lex (· < ·) b c → List.Lex (· < ·) a c
  | [], _ :: _, _ :: _, .nil, .rel _ => .nil
  | [], _ :: _, _ :: _, .nil, .cons _ => .nil
  | _ :: _, _ :: _, _ :: _, .rel h1, .rel h2 => .rel (Nat.lt_trans h1 h2)
  | _ :: _, _ :: _, _ :: _, .rel h1, .cons _ => .rel h1
  | _ :: _, _ :: _, _ :: _, .cons _, .rel h2 => .rel h2
  | _ :: _, _ :: _, _ :: _, .cons h1, .cons h2 => .cons (list_lex_lt_trans h1 h2)

private theorem bytesCompare_lt_trans {a b c : Slice UInt8}
    (h1 : (Bytes.compare a b).toInt < 0) (h2 : (Bytes.compare b c).toInt < 0) :
    (Bytes.compare a c).toInt < 0 := by
  rw [Bytes.toInt_compare] at h1 h2 ⊢
  have hr1 := Bytes.cmpList_range a.data.toList b.data.toList
  have hr2 := Bytes.cmpList_range b.data.toList c.data.toList
  have heq1 : Bytes.cmpList a.data.toList b.data.toList = -1 := by omega
  have heq2 : Bytes.cmpList b.data.toList c.data.toList = -1 := by omega
  have hl1 := (Bytes.cmpList_neg_iff _ _).mp heq1
  have hl2 := (Bytes.cmpList_neg_iff _ _).mp heq2
  have hl3 := list_lex_lt_trans hl1 hl2
  have heq3 := (Bytes.cmpList_neg_iff _ _).mpr hl3
  omega

private theorem bytesCompare_lt_le_trans {a b c : Slice UInt8}
    (h1 : (Bytes.compare a b).toInt < 0) (h2 : (Bytes.compare b c).toInt ≤ 0) :
    (Bytes.compare a c).toInt < 0 := by
  by_cases hlt : (Bytes.compare b c).toInt < 0
  · exact bytesCompare_lt_trans h1 hlt
  · rw [Bytes.toInt_compare] at h1 h2 hlt ⊢
    have hzero : Bytes.cmpList b.data.toList c.data.toList = 0 := by omega
    have hbc := (Bytes.cmpList_eq_zero _ _).mp hzero
    rw [← hbc]
    exact h1

private theorem bytesCompare_lt_ge_trans {a b c : Slice UInt8}
    (h1 : (Bytes.compare a b).toInt < 0) (h2 : 0 ≤ (Bytes.compare a c).toInt) :
    0 ≤ (Bytes.compare b c).toInt := by
  by_cases hlt : (Bytes.compare b c).toInt < 0
  · have hac := bytesCompare_lt_trans h1 hlt; omega
  · omega

private theorem bytesCompare_lt_gt_trans {a b c : Slice UInt8}
    (h1 : (Bytes.compare a b).toInt < 0) (h2 : 0 < (Bytes.compare a c).toInt) :
    0 < (Bytes.compare b c).toInt := by
  by_cases hle : (Bytes.compare b c).toInt ≤ 0
  · have hac := bytesCompare_lt_le_trans h1 hle; omega
  · omega

private theorem ediv_ceil_mul_ge {a b : Int} (_ha : 0 ≤ a) (hb : 0 < b) :
    a ≤ (a + b - 1) / b * b := by
  have hdiv := Int.mul_ediv_add_emod (a + b - 1) b
  have hmod := Int.emod_lt_of_pos (a + b - 1) hb
  have hmul : (a + b - 1) / b * b = b * ((a + b - 1) / b) := Int.mul_comm _ _
  omega

private theorem int_mul_le_bound {a b A B : Int}
    (ha0 : 0 ≤ a) (ha : a ≤ A) (hb0 : 0 ≤ b) (hb : b ≤ B) :
    a * b ≤ A * B :=
  Int.le_trans (Int.mul_le_mul_of_nonneg_right ha hb0)
    (Int.mul_le_mul_of_nonneg_left hb (Int.le_trans ha0 ha))

private theorem bmod_eq_self {x : Int} (h1 : -2 ^ 63 ≤ x) (h2 : x < 2 ^ 63) :
    x.bmod (2 ^ 64) = x := by
  rw [Int.bmod]
  have hmod : x % (2 ^ 64 : Nat) = if 0 ≤ x then x else x + 2 ^ 64 := by omega
  split <;> omega

private theorem u16_conv_byte0 (v : UInt16) :
    ((conv v : UInt8).toNat : Int) = (v.toNat : Int) % 256 := by
  have h : (conv v : UInt8).toNat = v.toNat % 256 := by
    change (UInt8.ofInt (v.toNat : Int)).toNat = v.toNat % 256
    simp [UInt8.ofInt]; omega
  omega

private theorem u16_conv_byte1 (v : UInt16) :
    ((conv (v >>> 8) : UInt8).toNat : Int) = (v.toNat : Int) / 256 % 256 := by
  have h2 : (v >>> 8).toNat = v.toNat / 256 := by
    simp [UInt16.toNat_shiftRight, Nat.shiftRight_eq_div_pow]
  have h1 : (conv (v >>> 8) : UInt8).toNat = (v >>> 8).toNat % 256 := by
    change (UInt8.ofInt ((v >>> 8).toNat : Int)).toNat = (v >>> 8).toNat % 256
    rw [h2]; simp [UInt8.ofInt]; omega
  rw [h2] at h1
  omega

private theorem u16_conv_or_shift8 (b0 b1 : UInt8) :
    (((conv b0 : UInt16) ||| (conv b1 : UInt16) <<< 8).toNat : Int) =
      (b0.toNat : Int) + (b1.toNat : Int) * 256 := by
  have h0 : (conv b0 : UInt16) = b0.toUInt16 := by
    apply UInt16.toNat_inj.mp
    change (UInt16.ofInt (b0.toNat : Int)).toNat = b0.toUInt16.toNat
    have hb0 : b0.toNat < 256 := b0.toNat_lt
    simp [UInt16.ofInt, UInt8.toNat_toUInt16]; omega
  have h1 : (conv b1 : UInt16) = b1.toUInt16 := by
    apply UInt16.toNat_inj.mp
    change (UInt16.ofInt (b1.toNat : Int)).toNat = b1.toUInt16.toNat
    have hb1 : b1.toNat < 256 := b1.toNat_lt
    simp [UInt16.ofInt, UInt8.toNat_toUInt16]; omega
  rw [h0, h1]
  have hb0 : b0.toNat < 256 := b0.toNat_lt
  have hb1 : b1.toNat < 256 := b1.toNat_lt
  have hnat : (b0.toNat ||| (b1.toNat <<< 8)) = b0.toNat + b1.toNat * 256 := by
    apply Nat.eq_of_testBit_eq
    intro i
    rw [Nat.testBit_or, Nat.testBit_shiftLeft]
    have hcomm : b0.toNat + b1.toNat * 256 = 2 ^ 8 * b1.toNat + b0.toNat := by omega
    rw [hcomm]
    by_cases hi : i < 8
    · have hdiv : (2 ^ 8 * b1.toNat + b0.toNat) / 2 ^ i = 2 ^ (8 - i) * b1.toNat + b0.toNat / 2 ^ i := by
        have hpow : (2 : Nat) ^ 8 = 2 ^ i * 2 ^ (8 - i) := by rw [← Nat.pow_add]; congr 1; omega
        rw [hpow, Nat.mul_assoc, Nat.mul_add_div (Nat.pow_pos (by omega))]
      have heven : 2 ^ (8 - i) * b1.toNat % 2 = 0 := by
        have h1 : 8 - i = (7 - i) + 1 := by omega
        rw [h1, Nat.pow_succ, Nat.mul_comm _ 2, Nat.mul_assoc]
        exact Nat.mul_mod_right 2 _
      simp only [Nat.not_le.mpr hi, decide_false, Bool.false_and, Bool.or_false,
        Nat.testBit_eq_decide_div_mod_eq, hdiv]
      rw [Nat.add_mod, heven, Nat.zero_add, Nat.mod_mod]
    · have hge : 8 ≤ i := by omega
      have hb0' : b0.toNat < 2 ^ 8 := hb0
      have hzero : b0.toNat / 2 ^ i = 0 :=
        Nat.div_eq_of_lt (Nat.lt_of_lt_of_le hb0' (Nat.pow_le_pow_right (by omega) hge))
      have hdiv : (2 ^ 8 * b1.toNat + b0.toNat) / 2 ^ i = b1.toNat / 2 ^ (i - 8) := by
        have hpow : (2 : Nat) ^ i = 2 ^ 8 * 2 ^ (i - 8) := by rw [← Nat.pow_add]; congr 1; omega
        rw [hpow, ← Nat.div_div_eq_div_mul, Nat.mul_add_div (by omega), Nat.div_eq_of_lt hb0, Nat.add_zero]
      simp only [hge, decide_true, Bool.true_and, Nat.testBit_eq_decide_div_mod_eq, hdiv, hzero]
      simp
  have hbv : (b0.toUInt16 ||| b1.toUInt16 <<< 8).toNat = b0.toNat + b1.toNat * 256 := by
    simp only [UInt16.toNat_or, UInt16.toNat_shiftLeft, UInt8.toNat_toUInt16]
    have h8 : UInt16.toNat 8 % 16 = 8 := rfl
    have hpow : (2 : Nat) ^ 16 = 65536 := rfl
    rw [h8, hpow]
    have hmod : (b1.toNat <<< 8) % 65536 = b1.toNat <<< 8 := by
      rw [Nat.shiftLeft_eq]; omega
    rw [hmod]
    exact hnat
  omega

private theorem u32_conv_byte (v : UInt32) (k : UInt32) (hk : k.toNat < 32) :
    ((conv (v >>> k) : UInt8).toNat : Int) = (v.toNat : Int) / (2 ^ k.toNat : Nat) % 256 := by
  have h1 : ∀ n : Nat, (UInt8.ofInt (n : Int)).toNat = n % 256 := fun n => by
    simp [UInt8.ofInt]; omega
  have hc : (conv (v >>> k) : UInt8).toNat = (v >>> k).toNat % 256 := h1 (v >>> k).toNat
  have h2 : (v >>> k).toNat = v.toNat / 2 ^ k.toNat := by
    simp [UInt32.toNat_shiftRight, Nat.mod_eq_of_lt hk, Nat.shiftRight_eq_div_pow]
  rw [hc, h2, Int.natCast_emod, Int.natCast_ediv]
  rfl

private theorem append_gt_sorted {s s' : Slice UInt64} {x : UInt64}
    (hsz : s'.data.size = s.data.size + 1)
    (helem : ∀ k : Nat, s'.data[k]! = if k = s.data.size then x else s.data[k]!)
    (hsorted : ∀ a b : Int, (0 ≤ a ∧ a < b) ∧ b < s.data.size → (s.data[a.toNat]!.toNat : Int) < s.data[b.toNat]!.toNat)
    (hgt : ∀ a : Int, 0 ≤ a ∧ a < s.data.size → (s.data[a.toNat]!.toNat : Int) < x.toNat) :
    ∀ a b : Int, (0 ≤ a ∧ a < b) ∧ b < s'.data.size → (s'.data[a.toNat]!.toNat : Int) < s'.data[b.toNat]!.toNat := by
  intro a b hab
  rw [helem a.toNat, helem b.toNat]
  have ha : a.toNat ≠ s.data.size := by omega
  simp only [ha, ↓reduceIte]
  by_cases hb : b.toNat = s.data.size
  · simp only [hb, ↓reduceIte]; exact hgt a ⟨by omega, by omega⟩
  · simp only [hb, ↓reduceIte]; exact hsorted a b ⟨⟨by omega, by omega⟩, by omega⟩

private theorem append_ge2 {s s' : Slice UInt64} {x : UInt64}
    (hsz : s'.data.size = s.data.size + 1)
    (helem : ∀ k : Nat, s'.data[k]! = if k = s.data.size then x else s.data[k]!)
    (hge : ∀ a : Int, 0 ≤ a ∧ a < s.data.size → (2 : Int) ≤ s.data[a.toNat]!.toNat)
    (hx : (2 : Int) ≤ x.toNat) :
    ∀ a : Int, 0 ≤ a ∧ a < s'.data.size → (2 : Int) ≤ s'.data[a.toNat]!.toNat := by
  intro a ha
  rw [helem a.toNat]
  by_cases h : a.toNat = s.data.size
  · simp only [h, ↓reduceIte]; exact hx
  · simp only [h, ↓reduceIte]; exact hge a ⟨by omega, by omega⟩

private theorem append_lt_bound {s s' : Slice UInt64} {x : UInt64} {bound : Int}
    (hsz : s'.data.size = s.data.size + 1)
    (helem : ∀ k : Nat, s'.data[k]! = if k = s.data.size then x else s.data[k]!)
    (hlt : ∀ a : Int, 0 ≤ a ∧ a < s.data.size → (s.data[a.toNat]!.toNat : Int) < bound)
    (hx : (x.toNat : Int) < bound) :
    ∀ a : Int, 0 ≤ a ∧ a < s'.data.size → (s'.data[a.toNat]!.toNat : Int) < bound := by
  intro a ha
  rw [helem a.toNat]
  by_cases h : a.toNat = s.data.size
  · simp only [h, ↓reduceIte]; exact hx
  · simp only [h, ↓reduceIte]; exact hlt a ⟨by omega, by omega⟩

private theorem append_mem_old {s s' : Slice UInt64} {x target : UInt64}
    (hsz : s'.data.size = s.data.size + 1)
    (helem : ∀ k : Nat, s'.data[k]! = if k = s.data.size then x else s.data[k]!)
    (hmem : ∃ a : Int, (0 ≤ a ∧ a < s.data.size) ∧ (s.data[a.toNat]!.toNat : Int) = target.toNat) :
    ∃ a : Int, (0 ≤ a ∧ a < s'.data.size) ∧ (s'.data[a.toNat]!.toNat : Int) = target.toNat := by
  obtain ⟨a, ha, heq⟩ := hmem
  refine ⟨a, ⟨ha.1, by omega⟩, ?_⟩
  rw [helem a.toNat]
  have hne : a.toNat ≠ s.data.size := by omega
  simp only [hne, ↓reduceIte, heq]

private theorem append_mem_new {s s' : Slice UInt64} {x : UInt64}
    (hsz : s'.data.size = s.data.size + 1)
    (helem : ∀ k : Nat, s'.data[k]! = if k = s.data.size then x else s.data[k]!) :
    ∃ a : Int, (0 ≤ a ∧ a < s'.data.size) ∧ (s'.data[a.toNat]!.toNat : Int) = x.toNat := by
  refine ⟨(s.data.size : Int), ⟨by omega, by omega⟩, ?_⟩
  rw [helem (s.data.size : Int).toNat]
  simp only [Int.toNat_natCast, ↓reduceIte]

-- =========================================================================
-- B+Tree Node Operations (btree.go)
-- =========================================================================

theorem LeafFindIndex.correct : LeafFindIndex.spec := by
  intro entries key
  vcgen [LeafFindIndex]
  all_goals try (go_norm <;> omega)
  case vc1 =>
    go_norm
    refine ⟨⟨⟨by omega, by omega⟩, by omega⟩, fun k hk => by omega, fun k hk => by omega⟩
  case vc4 =>
    rename_i hinv k hk
    go_norm
    exact hinv.2.1 k hk
  case vc5 =>
    rename_i hinv k hk
    go_norm
    exact hinv.2.2.1 k ⟨by omega, hk.2⟩
  case vc8 =>
    rename_i hs mb hinv hlt item hitem cmpRes hcmpSpec hcmp
    go_norm
    have hmid : (Bytes.compare entries.data[(lo.toInt + (hi.toInt - lo.toInt) / 2).toNat]!.Key key).toInt < 0 := by
      have := hcmpSpec.1; omega
    obtain ⟨_, ⟨⟨_, _⟩, _⟩, hlo, hhi⟩ := hinv
    refine ⟨by omega, ⟨⟨by omega, by omega⟩, by omega⟩, fun k hk => ?_, hhi⟩
    by_cases hkl : k < lo.toInt
    · exact hlo k ⟨hk.1, hkl⟩
    · by_cases hkeq : k = lo.toInt + (hi.toInt - lo.toInt) / 2
      · subst hkeq; exact hmid
      · have hltm := hs k (lo.toInt + (hi.toInt - lo.toInt) / 2) ⟨⟨hk.1, by omega⟩, by omega⟩
        exact bytesCompare_lt_trans hltm hmid
  case vc9 =>
    rename_i hs mb hinv hlt item hitem cmpRes hcmpSpec hcmp
    go_norm
    have hmid : 0 ≤ (Bytes.compare entries.data[(lo.toInt + (hi.toInt - lo.toInt) / 2).toNat]!.Key key).toInt := by
      have := hcmpSpec.1; omega
    obtain ⟨_, ⟨⟨_, _⟩, _⟩, hlo, hhi⟩ := hinv
    refine ⟨by omega, ⟨⟨by omega, by omega⟩, by omega⟩, hlo, fun k hk => ?_⟩
    by_cases hkeq : k = lo.toInt + (hi.toInt - lo.toInt) / 2
    · subst hkeq; exact hmid
    · have hltm := hs (lo.toInt + (hi.toInt - lo.toInt) / 2) k ⟨⟨by omega, by omega⟩, hk.2⟩
      exact bytesCompare_lt_ge_trans hltm hmid
  case vc10 =>
    rename_i hs mb hinv hexit
    go_norm
    obtain ⟨_, hb, hlo, hhi⟩ := hinv
    exact ⟨hb, hlo, hhi, by omega⟩
go_spec LeafFindIndex.correct

theorem BranchChildIndex.correct : BranchChildIndex.spec := by
  intro entries key
  vcgen [BranchChildIndex]
  all_goals try (go_norm <;> omega)
  case vc1 =>
    go_norm
    refine ⟨⟨⟨by omega, by omega⟩, by omega⟩, fun k hk => by omega, fun k hk => by omega⟩
  case vc5 =>
    rename_i hs hinv hzero hlt1
    go_norm
    exact hinv.2.2.1 1 ⟨by omega, by omega⟩
  case vc8 =>
    rename_i hs hinv hnz hpos
    go_norm
    exact hinv.2.1 (lo.toInt - 1) ⟨by omega, by omega⟩
  case vc9 =>
    rename_i hs hinv hnz hlt
    go_norm
    have hidx : lo.toInt - 1 + 1 = lo.toInt := by omega
    rw [hidx]
    exact hinv.2.2.1 lo.toInt ⟨by omega, by omega⟩
  case vc12 =>
    rename_i hs mb hinv hlt item hitem cmpRes hcmpSpec hcmp
    go_norm
    have hmid : (Bytes.compare entries.data[(lo.toInt + (hi.toInt - lo.toInt) / 2).toNat]!.Key key).toInt ≤ 0 := by
      have := hcmpSpec.1; omega
    obtain ⟨_, ⟨⟨_, _⟩, _⟩, hlo, hhi⟩ := hinv
    refine ⟨by omega, ⟨⟨by omega, by omega⟩, by omega⟩, fun k hk => ?_, hhi⟩
    by_cases hkl : k < lo.toInt
    · exact hlo k ⟨hk.1, hkl⟩
    · by_cases hkeq : k = lo.toInt + (hi.toInt - lo.toInt) / 2
      · subst hkeq; exact hmid
      · have hltm := hs.2 k (lo.toInt + (hi.toInt - lo.toInt) / 2) ⟨⟨hk.1, by omega⟩, by omega⟩
        exact Int.le_of_lt (bytesCompare_lt_le_trans hltm hmid)
  case vc13 =>
    rename_i hs mb hinv hlt item hitem cmpRes hcmpSpec hcmp
    go_norm
    have hmid : 0 < (Bytes.compare entries.data[(lo.toInt + (hi.toInt - lo.toInt) / 2).toNat]!.Key key).toInt := by
      have := hcmpSpec.1; omega
    obtain ⟨_, ⟨⟨_, _⟩, _⟩, hlo, hhi⟩ := hinv
    refine ⟨by omega, ⟨⟨by omega, by omega⟩, by omega⟩, hlo, fun k hk => ?_⟩
    by_cases hkeq : k = lo.toInt + (hi.toInt - lo.toInt) / 2
    · subst hkeq; exact hmid
    · have hltm := hs.2 (lo.toInt + (hi.toInt - lo.toInt) / 2) k ⟨⟨by omega, by omega⟩, hk.2⟩
      exact bytesCompare_lt_gt_trans hltm hmid
  case vc14 =>
    rename_i hs mb hinv hexit
    go_norm
    obtain ⟨_, hb, hlo, hhi⟩ := hinv
    exact ⟨hb, hlo, hhi, by omega⟩
go_spec BranchChildIndex.correct

theorem FindBestSplitMid.correct : FindBestSplitMid.spec := by
  intro itemBytes pageSize maxKeys
  vcgen [FindBestSplitMid]
  all_goals try (go_norm <;> omega)
  case vc2 =>
    go_norm
    refine ⟨⟨by omega, by omega⟩, ⟨by omega, by simp⟩, Or.inl trivial, fun h => by omega⟩
  case vc16 =>
    rename_i hpre mb hinv hlt a ha
    go_norm
    have hitem := hpre.2.2.2 i.toInt ⟨by omega, by omega⟩
    have hmul := int_mul_le_bound (a := i.toInt) (b := pageSize.toInt)
      (A := 100000) (B := 1000000000) (by omega) (by omega) (by omega) (by omega)
    have hstep : (i.toInt + 1) * pageSize.toInt = i.toInt * pageSize.toInt + pageSize.toInt := by
      rw [Int.add_mul, Int.one_mul]
    rw [bmod_eq_self (by omega) (by omega)]
    omega
  all_goals
    go_norm
    have hpre := ‹(256 ≤ pageSize.toInt ∧ pageSize.toInt ≤ 1000000000) ∧
      (0 ≤ maxKeys.toInt ∧ maxKeys.toInt ≤ 1000000000) ∧
      (itemBytes.data.size : Int) ≤ 100000 ∧
      ∀ (i : Int), 0 ≤ i ∧ i < ↑itemBytes.data.size →
        0 ≤ itemBytes.data[i.toNat]!.toInt ∧ itemBytes.data[i.toNat]!.toInt ≤ pageSize.toInt›
    have hitem := hpre.2.2.2 (mid.toInt - 1) ⟨by omega, by omega⟩
    have hmul := int_mul_le_bound (a := mid.toInt - 1) (b := pageSize.toInt)
      (A := 100000) (B := 1000000000) (by omega) (by omega) (by omega) (by omega)
    have hstep : (mid.toInt + 1 - 1) * pageSize.toInt = (mid.toInt - 1) * pageSize.toInt + pageSize.toInt := by
      have : mid.toInt + 1 - 1 = (mid.toInt - 1) + 1 := by omega
      rw [this, Int.add_mul, Int.one_mul]
    rw [bmod_eq_self (by omega) (by omega)]
    omega
go_spec FindBestSplitMid.correct

theorem NextGreedyChunkEnd.correct : NextGreedyChunkEnd.spec := by
  intro itemBytes start pageSize maxKeys
  vcgen [NextGreedyChunkEnd]
  all_goals try (go_norm <;> omega)
  case vc3 =>
    rename_i hpre a ha
    go_norm
    have hitem := hpre.2.2.2 start.toInt ⟨by omega, by omega⟩
    have h1 : (start.toInt + 1 - start.toInt) * pageSize.toInt = pageSize.toInt := by
      have : start.toInt + 1 - start.toInt = 1 := by omega
      rw [this, Int.one_mul]
    rw [bmod_eq_self (by omega) (by omega)]
    omega
  case vc11 =>
    rename_i hpre a0 mb a ha0 hinv hlt ha hfit hmax
    go_norm
    have hitem := hpre.2.2.2 «end».toInt ⟨by omega, by omega⟩
    have hmul := int_mul_le_bound (a := «end».toInt - start.toInt) (b := pageSize.toInt)
      (A := 100000) (B := 1000000000) (by omega) (by omega) (by omega) (by omega)
    have hstep : («end».toInt + 1 - start.toInt) * pageSize.toInt =
        («end».toInt - start.toInt) * pageSize.toInt + pageSize.toInt := by
      have : «end».toInt + 1 - start.toInt = («end».toInt - start.toInt) + 1 := by omega
      rw [this, Int.add_mul, Int.one_mul]
    rw [bmod_eq_self (by omega) (by omega)]
    omega
go_spec NextGreedyChunkEnd.correct

-- =========================================================================
-- Binary Codecs (codec.go)
-- =========================================================================

theorem putU16LE.correct : putU16LE.spec := by
  intro buf off v
  vcgen [putU16LE]
  all_goals try (go_norm <;> omega)
  case vc6 =>
    rename_i hpre s1 hs1 s2 hs2
    go_norm
    rw [hs2.2, hs1.2]
    have hne : off.toInt.toNat ≠ (off.toInt + 1).toNat := by omega
    simp only [hne, ↓reduceIte]
    exact u16_conv_byte0 v
  case vc7 =>
    rename_i hpre s1 hs1 s2 hs2
    go_norm
    rw [hs2.2]
    simp only [↓reduceIte]
    exact u16_conv_byte1 v
go_spec putU16LE.correct

theorem getU16LE.correct : getU16LE.spec := by
  intro buf off
  vcgen [getU16LE]
  all_goals try (go_norm <;> omega)
  case vc5 =>
    rename_i hpre b0 hb0 b1 hb1
    go_norm
    rw [← hb0, ← hb1]
    exact u16_conv_or_shift8 b0 b1
go_spec getU16LE.correct

theorem putU32LE.correct : putU32LE.spec := by
  intro buf off v
  vcgen [putU32LE]
  all_goals try (go_norm <;> omega)
  case vc10 =>
    rename_i hpre s1 hs1 s2 hs2 s3 hs3 s4 hs4
    go_norm
    rw [hs4.2, hs3.2, hs2.2, hs1.2]
    have h1 : off.toInt.toNat ≠ (off.toInt + 3).toNat := by omega
    have h2 : off.toInt.toNat ≠ (off.toInt + 2).toNat := by omega
    have h3 : off.toInt.toNat ≠ (off.toInt + 1).toNat := by omega
    simp only [h1, h2, h3, ↓reduceIte]
    have h0 := u32_conv_byte v 0 (by decide)
    simpa using h0
  case vc11 =>
    rename_i hpre s1 hs1 s2 hs2 s3 hs3 s4 hs4
    go_norm
    rw [hs4.2, hs3.2, hs2.2]
    have h1 : (off.toInt + 1).toNat ≠ (off.toInt + 3).toNat := by omega
    have h2 : (off.toInt + 1).toNat ≠ (off.toInt + 2).toNat := by omega
    simp only [h1, h2, ↓reduceIte]
    have h8 := u32_conv_byte v 8 (by decide)
    simpa using h8
  case vc12 =>
    rename_i hpre s1 hs1 s2 hs2 s3 hs3 s4 hs4
    go_norm
    rw [hs4.2, hs3.2]
    have h1 : (off.toInt + 2).toNat ≠ (off.toInt + 3).toNat := by omega
    simp only [h1, ↓reduceIte]
    have h16 := u32_conv_byte v 16 (by decide)
    simpa using h16
  case vc13 =>
    rename_i hpre s1 hs1 s2 hs2 s3 hs3 s4 hs4
    go_norm
    rw [hs4.2]
    simp only [↓reduceIte]
    have h24 := u32_conv_byte v 24 (by decide)
    simpa using h24
go_spec putU32LE.correct

theorem getU32LE.correct : getU32LE.spec := by
  intro buf off
  go_verify [getU32LE]
go_spec getU32LE.correct

theorem putU64LE.correct : putU64LE.spec := by
  intro buf off v
  go_verify [putU64LE]
go_spec putU64LE.correct

theorem getU64LE.correct : getU64LE.spec := by
  intro buf off
  go_verify [getU64LE]
go_spec getU64LE.correct

theorem writePageHeader.correct : writePageHeader.spec := by
  intro buf h
  go_verify [writePageHeader]
go_spec writePageHeader.correct

theorem EncodePageHeader.correct : EncodePageHeader.spec := by
  intro h
  go_verify [EncodePageHeader]
go_spec EncodePageHeader.correct

theorem DecodePageHeader.correct : DecodePageHeader.spec := by
  intro buf
  go_verify [DecodePageHeader]
go_spec DecodePageHeader.correct

theorem MetaSlot.correct : MetaSlot.spec := by
  intro txid
  go_verify [MetaSlot]
go_spec MetaSlot.correct

theorem EncodeMetaPage.correct : EncodeMetaPage.spec := by
  intro pageSize slot m
  go_verify [EncodeMetaPage]
go_spec EncodeMetaPage.correct

theorem DecodeMetaPayload.correct : DecodeMetaPayload.spec := by
  intro buf slot h
  go_verify [DecodeMetaPayload]
go_spec DecodeMetaPayload.correct

theorem MaxFreelistIDsPerPage.correct : MaxFreelistIDsPerPage.spec := by
  intro pageSize
  go_verify [MaxFreelistIDsPerPage]
go_spec MaxFreelistIDsPerPage.correct

theorem EncodeFreelistPage.correct : EncodeFreelistPage.spec := by
  intro pageSize pgid txid next ids
  go_verify [EncodeFreelistPage]
go_spec EncodeFreelistPage.correct

theorem DecodeFreelistPage.correct : DecodeFreelistPage.spec := by
  intro buf h
  go_verify [DecodeFreelistPage]
go_spec DecodeFreelistPage.correct

-- =========================================================================
-- MVCC Freelist Math & Sorted-Slice Pool (freelist.go)
-- =========================================================================

theorem ReleaseBound.correct : ReleaseBound.spec := by
  intro currentTxID hasReader minActiveReaderTxID
  go_verify [ReleaseBound]
go_spec ReleaseBound.correct

theorem ComputeFreelistPageCount.correct : ComputeFreelistPageCount.spec := by
  intro initialAllLen freeCount localFreeLen perPage
  vcgen [ComputeFreelistPageCount]
  all_goals try (go_norm <;> omega)
  all_goals
    go_norm
    have h1 := ediv_ceil_mul_ge (a := initialAllLen.toInt + localFreeLen.toInt) (b := perPage.toInt + 1) (by omega) (by omega)
    have harg : initialAllLen.toInt + localFreeLen.toInt + (perPage.toInt + 1) - 1 =
        initialAllLen.toInt + localFreeLen.toInt + perPage.toInt := by omega
    rw [harg, Int.mul_add, Int.mul_one] at h1
    have h2 := ediv_ceil_mul_ge (a := initialAllLen.toInt - freeCount.toInt) (b := perPage.toInt) (by omega) (by omega)
    have hmul_p : ∀ x y : Int, x ≤ y → x * perPage.toInt ≤ y * perPage.toInt :=
      fun x y h => Int.mul_le_mul_of_nonneg_right h (by omega)
    try simp_all only []
    all_goals
      first
      | omega
      | (have := hmul_p ((initialAllLen.toInt + localFreeLen.toInt + perPage.toInt) / (perPage.toInt + 1)) 1 (by omega); omega)
      | (have := hmul_p ((initialAllLen.toInt - freeCount.toInt + perPage.toInt - 1) / perPage.toInt)
           ((initialAllLen.toInt + localFreeLen.toInt + perPage.toInt) / (perPage.toInt + 1)) (by omega); omega)
      | (have := hmul_p ((initialAllLen.toInt + localFreeLen.toInt + perPage.toInt) / (perPage.toInt + 1))
           ((initialAllLen.toInt - freeCount.toInt + perPage.toInt - 1) / perPage.toInt) (by omega); omega)
      | (have := hmul_p ((initialAllLen.toInt - freeCount.toInt + perPage.toInt - 1) / perPage.toInt) 1 (by omega); omega)
      | (have := hmul_p 1 ((initialAllLen.toInt + localFreeLen.toInt + perPage.toInt) / (perPage.toInt + 1)) (by omega); omega)
      | (have := hmul_p 0 ((initialAllLen.toInt + localFreeLen.toInt + perPage.toInt) / (perPage.toInt + 1)) (by omega); omega)
      | (have := hmul_p 0 ((initialAllLen.toInt - freeCount.toInt + perPage.toInt - 1) / perPage.toInt) (by omega); omega)
go_spec ComputeFreelistPageCount.correct

theorem InsertSortedPageID.correct : InsertSortedPageID.spec := by
  intro sorted id
  vcgen [InsertSortedPageID]
  all_goals try (go_norm <;> omega)
  case vc3 =>
    go_norm
    refine ⟨⟨by omega, by omega⟩, by omega, fun k hk => by omega⟩
  case vc4 =>
    rename_i hpre hlt2 empty hempty hinv a b hab
    go_norm
    obtain ⟨_, hsz, hmap, _⟩ := hinv
    rw [hmap a ⟨by omega, by omega⟩, hmap b ⟨by omega, by omega⟩]
    exact hpre.2.1 a b ⟨⟨by omega, by omega⟩, by omega⟩
  case vc5 =>
    rename_i hpre hlt2 empty hempty hinv a ha
    go_norm
    obtain ⟨_, hsz, hmap, _⟩ := hinv
    rw [hmap a ⟨by omega, by omega⟩]
    exact hpre.2.2 a ⟨by omega, by omega⟩
  case vc11 =>
    rename_i hpre hlt2 empty hempty mb hinv hlt val hval out' hout'
    go_norm
    obtain ⟨_, ⟨_, _⟩, hsz, hmap⟩ := hinv
    refine ⟨by omega, ⟨by omega, by omega⟩, by omega, fun k hk => ?_⟩
    rw [hout'.2 k.toNat]
    by_cases hkeq : k.toNat = out.data.size
    · simp only [hkeq, ↓reduceIte, hval]
      have hidx : i.toInt.toNat = out.data.size := by omega
      rw [hidx]
    · simp only [hkeq, ↓reduceIte]
      exact hmap k ⟨hk.1, by omega⟩
  case vc12 =>
    rename_i hpre hlt2 empty hempty mb hinv hexit
    go_norm
    obtain ⟨_, hb, hsz, hmap⟩ := hinv
    exact ⟨hb, hsz, hmap, by omega⟩
  case vc13 =>
    go_norm
    refine ⟨⟨by omega, by omega⟩, by omega,
      fun a b h => by omega, fun a h => by omega, fun a h => by omega, fun _ a h => by omega⟩
  case vc14 =>
    go_norm
    cases inserted <;> simp_all <;> omega
  case vc15 =>
    rename_i hpre hge2 empty hempty hinv hnotins out' hout' a b hab
    go_norm
    have hins : inserted = false := by cases inserted <;> simp_all
    obtain ⟨_, _, _, hsort, _, hltid, _, _, _⟩ := hinv
    exact append_gt_sorted hout'.1 hout'.2 hsort (hltid hins) a b hab
  case vc16 =>
    rename_i hpre hge2 empty hempty hinv hnotins out' hout' a ha
    go_norm
    exact append_ge2 hout'.1 hout'.2 hinv.2.2.2.2.1 (by omega) a ha
  case vc17 =>
    go_norm
    cases inserted <;> simp_all <;> omega
  case vc18 =>
    rename_i hpre hge2 empty hempty hinv hnotins out' hout' _
    go_norm
    exact append_mem_new hout'.1 hout'.2
  case vc19 =>
    go_norm
    cases inserted <;> simp_all <;> omega
  case vc20 =>
    go_norm
    simp_all
  case vc21 =>
    go_norm
    simp_all
    omega
  case vc22 =>
    rename_i hpre hge2 empty hempty hinv hins _
    go_norm
    cases inserted <;> simp_all
  case vc25 =>
    go_norm
    cases inserted <;> simp_all <;> omega
  case vc26 =>
    go_norm
    cases inserted <;> simp_all <;> omega
  case vc27 =>
    rename_i hpre hge2 empty hempty mb hinv hlt val hval hcond out1 hout1 out2 hout2
    go_norm
    have hins : inserted = false := by cases inserted <;> simp_all
    obtain ⟨_, ⟨_, _⟩, hszf, _, hsort, hge, hltid, _, hltcur⟩ := hinv
    have hsz0 : (out.data.size : Int) = i_1.toInt := hszf hins
    have hvge2 : (2 : Int) ≤ val.toNat := by rw [hval]; exact hpre.2.2 i_1.toInt ⟨by omega, by omega⟩
    have hsort1 := append_gt_sorted hout1.1 hout1.2 hsort (hltid hins)
    have hge1 := append_ge2 hout1.1 hout1.2 hge (by omega)
    have hltv1 := append_lt_bound (bound := val.toNat) hout1.1 hout1.2 (by
      intro a ha; rw [hval]; exact hltcur hlt a ha) (by omega)
    have hsort2 := append_gt_sorted hout2.1 hout2.2 hsort1 hltv1
    have hge2' := append_ge2 hout2.1 hout2.2 hge1 hvge2
    have hmem1 := append_mem_new hout1.1 hout1.2
    have hmem2 := append_mem_old hout2.1 hout2.2 hmem1
    refine ⟨by omega, ⟨by omega, by omega⟩, by omega, hsort2, hge2', hmem2, fun hnext => ?_⟩
    have hvnext : (val.toNat : Int) < sorted.data[(i_1.toInt + 1).toNat]!.toNat := by
      rw [hval]; exact hpre.2.1 i_1.toInt (i_1.toInt + 1) ⟨⟨by omega, by omega⟩, by omega⟩
    have hltn1 := append_lt_bound (bound := sorted.data[(i_1.toInt + 1).toNat]!.toNat) hout1.1 hout1.2
      (fun a ha => Int.lt_trans (hltcur hlt a ha) (hpre.2.1 i_1.toInt (i_1.toInt + 1) ⟨⟨by omega, by omega⟩, by omega⟩))
      (by omega)
    exact append_lt_bound hout2.1 hout2.2 hltn1 hvnext
  case vc28 =>
    go_norm
    cases inserted <;> simp_all <;> omega
  case vc29 =>
    rename_i hpre hge2 empty hempty mb hinv hlt val hval hcond1 hcond2 out' hout'
    go_norm
    have hins : inserted = false := by cases inserted <;> simp_all
    obtain ⟨_, ⟨_, _⟩, hszf, _, hsort, hge, hltid, _, hltcur⟩ := hinv
    have hsz0 : (out.data.size : Int) = i_1.toInt := hszf hins
    have hvge2 : (2 : Int) ≤ val.toNat := by rw [hval]; exact hpre.2.2 i_1.toInt ⟨by omega, by omega⟩
    have hsort' := append_gt_sorted hout'.1 hout'.2 hsort (by
      intro a ha; rw [hval]; exact hltcur hlt a ha)
    have hge' := append_ge2 hout'.1 hout'.2 hge hvge2
    have hmem' : ∃ a : Int, (0 ≤ a ∧ a < out'.data.size) ∧ (out'.data[a.toNat]!.toNat : Int) = id.toNat := by
      have := append_mem_new hout'.1 hout'.2
      simpa [hcond2.2] using this
    refine ⟨by omega, ⟨by omega, by omega⟩, by omega, hsort', hge', hmem', fun hnext => ?_⟩
    have hvnext : (val.toNat : Int) < sorted.data[(i_1.toInt + 1).toNat]!.toNat := by
      rw [hval]; exact hpre.2.1 i_1.toInt (i_1.toInt + 1) ⟨⟨by omega, by omega⟩, by omega⟩
    exact append_lt_bound hout'.1 hout'.2
      (fun a ha => Int.lt_trans (hltcur hlt a ha) (hpre.2.1 i_1.toInt (i_1.toInt + 1) ⟨⟨by omega, by omega⟩, by omega⟩))
      hvnext
  case vc30 =>
    go_norm
    cases inserted <;> simp_all <;> omega
  case vc31 =>
    rename_i hpre hge2 empty hempty mb hinv hlt val hval hcond1 hcond2 out' hout'
    go_norm
    obtain ⟨_, ⟨_, _⟩, hszf, hszt, hsort, hge, hltid, hmem, hltcur⟩ := hinv
    have hvge2 : (2 : Int) ≤ val.toNat := by rw [hval]; exact hpre.2.2 i_1.toInt ⟨by omega, by omega⟩
    have hsort' := append_gt_sorted hout'.1 hout'.2 hsort (by
      intro a ha; rw [hval]; exact hltcur hlt a ha)
    have hge' := append_ge2 hout'.1 hout'.2 hge hvge2
    refine ⟨by omega, ⟨by omega, by omega⟩, fun hf => by have := hszf hf; omega,
      fun ht => by have := hszt ht; omega, hsort', hge', fun hf => ?_, fun ht => ?_, fun hnext => ?_⟩
    · have hvltid : (val.toNat : Int) < id.toNat := by
        rw [hf] at hcond1 hcond2
        simp only [Bool.not_false, Bool.true_and, decide_eq_false_iff_not, Nat.not_lt] at hcond1 hcond2
        have hne : id.toNat ≠ val.toNat := fun h => hcond2 (UInt64.toNat_inj.mp h)
        omega
      exact append_lt_bound hout'.1 hout'.2 (hltid hf) hvltid
    · exact append_mem_old hout'.1 hout'.2 (hmem ht)
    · have hvnext : (val.toNat : Int) < sorted.data[(i_1.toInt + 1).toNat]!.toNat := by
        rw [hval]; exact hpre.2.1 i_1.toInt (i_1.toInt + 1) ⟨⟨by omega, by omega⟩, by omega⟩
      exact append_lt_bound hout'.1 hout'.2
        (fun a ha => Int.lt_trans (hltcur hlt a ha) (hpre.2.1 i_1.toInt (i_1.toInt + 1) ⟨⟨by omega, by omega⟩, by omega⟩))
        hvnext
  case vc32 =>
    rename_i hpre hge2 empty hempty mb hinv hexit
    go_norm
    obtain ⟨_, h1, h2, h3, h4, h5, h6, h7, h8⟩ := hinv
    exact ⟨h1, h2, h3, h4, h5, h6, h7, h8, by omega⟩
go_spec InsertSortedPageID.correct

theorem PopLowestPageID.correct : PopLowestPageID.spec := by
  intro sorted
  vcgen [PopLowestPageID]
  all_goals try (go_norm <;> omega)
  case vc1 =>
    go_norm
    refine ⟨⟨fun _ => trivial, fun _ => by omega⟩,
      fun i j h => by omega, fun i h => by omega⟩
  case vc6 =>
    go_norm
    refine ⟨⟨by omega, by omega⟩, by omega, fun k hk => by omega⟩
  case vc7 =>
    rename_i hpre hne first hfirst empty hempty hinv
    go_norm
    obtain ⟨_, hsz, hmap, _⟩ := hinv
    refine ⟨by constructor <;> intro h; exact hne h; exact False.elim h,
      ⟨by rw [hfirst], by rw [hfirst]; exact hpre.2.2 0 ⟨by omega, by omega⟩⟩, by omega, ?_, ?_, ?_⟩
    · intro k1 k2 hk
      rw [hmap k1 ⟨by omega, by omega⟩, hmap k2 ⟨by omega, by omega⟩]
      exact hpre.2.1 (k1 + 1) (k2 + 1) ⟨⟨by omega, by omega⟩, by omega⟩
    · intro k hk
      rw [hmap k ⟨by omega, by omega⟩]
      exact hpre.2.2 (k + 1) ⟨by omega, by omega⟩
    · intro k hk
      rw [hfirst, hmap k ⟨by omega, by omega⟩]
      exact hpre.2.1 0 (k + 1) ⟨⟨by omega, by omega⟩, by omega⟩
  case vc11 =>
    rename_i hpre hne first hfirst empty hempty mb hinv hlt val hval rest' hrest'
    go_norm
    obtain ⟨_, ⟨_, _⟩, hsz, hmap⟩ := hinv
    refine ⟨by omega, ⟨by omega, by omega⟩, by omega, fun k hk => ?_⟩
    rw [hrest'.2 k.toNat]
    by_cases hkeq : k.toNat = rest.data.size
    · simp only [hkeq, ↓reduceIte, hval]
      have hidx : (k + 1).toNat = i.toInt.toNat := by omega
      rw [hidx]
    · simp only [hkeq, ↓reduceIte]
      exact hmap k ⟨hk.1, by omega⟩
  case vc12 =>
    rename_i hpre hne first hfirst empty hempty mb hinv hexit
    go_norm
    obtain ⟨_, hb, hsz, hmap⟩ := hinv
    exact ⟨hb, hsz, hmap, by omega⟩
go_spec PopLowestPageID.correct

-- =========================================================================
-- Dual-Meta & 4-Phase Protocol Guards (protocol.go)
-- =========================================================================

theorem SelectRecoveredMeta.correct : SelectRecoveredMeta.spec := by
  intro meta0 ok0 meta1 ok1
  go_verify [SelectRecoveredMeta]
go_spec SelectRecoveredMeta.correct

theorem ValidNextPhase.correct : ValidNextPhase.spec := by
  intro current next
  go_verify [ValidNextPhase]
go_spec ValidNextPhase.correct

end engine.leanverified.internal.kernel
