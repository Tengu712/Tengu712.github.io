## Introduction

本記事はRustのモジュール設計において個人的に綺麗だと思っている設計ルールを明文化した記事です。

Rustはファイルの分割によって名前空間の分割が起こる言語です。
GoやJavaのような異なるファイルで定義されたシンボルを同一名前空間に属していれば宣言なしに参照できる言語と違いますし、C/C++やAdaのような特殊なファイルにシンボルを宣言してこれを参照する言語とも違います。
この性質を理解せず、他言語と同じノリで設計を行うと、依存関係がしっちゃかめっちゃかになってしまいます。

本記事のアプローチは形式的な定義をもって関心分離の強制と相互依存の抑制を試みます。

## Assumptions

- 1クレートのすべてのモジュールを対象とする
- 対象外部のクレートのすべての公開シンボルは対象内部のいかなるモジュールからもuseできる
- 原則1ファイルは1モジュールを意味する
- mod.rsを書かない
- 制約外のことは自由にして良い

## Terms

- Root: 根モジュール。いかなるモジュールからも`mod`によって宣言されないモジュール
- Leaf: 葉モジュール。`mod`によるモジュールの宣言を一切含まないモジュール
- Parent: 親モジュール。自身からrootに向かって一つ辿った先のモジュール。rootには存在しない
- Children: 子モジュール。自身からすべてのleafに向かって一つ辿った先のすべてのモジュール
- Siblings: 兄弟モジュール。Parentのchildrenから自身を除いたすべてのモジュール。rootには存在しない
- Ancestors: 自身を含む祖先モジュール。自身からrootまで辿った際に現れるすべてのモジュール
- Lineage: 自身および子孫モジュール。自身からすべてのleafまで辿った際に現れるすべてのモジュール
- Use: 依存。明示的•暗黙的•間接的に拘らず自身と異なるモジュールのシンボルを参照すること。トレイト実装をモジュール $M_d$ で行い、その実装の定義をモジュール $M_r$ で利用した場合、 $M_r$ は $M_d$ をuseしていると見なす。マクロが定義されているモジュールを $M_m$ として、そのマクロ内で $M_m$ と異なるモジュール $M_s$ で定義されているシンボルの記述・生成がある場合、 $M_m$ は $M_s$ をuseしていると見なす
- Public use: 展開。Useしたシンボルを自身上で定義されたものとすること
- Cyclic use: 循環。互いに異なる $n$ 個 $(n ≥ 2)$ のlineage $L_1, \cdots, L_n$ について、各 $L_i$ が $L_{i+1}$ をuseしていること。ただし、 $L_{n+1}$ は $L_1$ とする
- LOC: コード行数。空白行・コメント・ドキュメントコメント・`use`・`mod`・`extern crate`を除いた行数

## Modules

- Basic Module: 次のすべてを満たすモジュール
  - Public useされない
- Partial Module: 次のすべてを満たすモジュール
  - 原則parentとして見なされ、以下の制約が自身に対してのみ自身を基準に適用される
  - Siblingsのpartial moduleとの間にcyclic useがない
  - Childrenのすべてはtest moduleである
  - Parentからpublic useされる
  - Parent以外からpublic useされない
  - Test moduleであるlineageからのuseを除き、parent以外からはモジュール名を指定してuseされない
  - 公開されない
- Utility Module: 次のすべてを満たすモジュール
  - Childrenのすべてはutility moduleあるいはtest moduleである
  - 外部クレートのモジュールを除くいかなるモジュールもuseしない
  - Public useされない
- Test Module: 次のすべてを満たすモジュール
  - `#[cfg(test)]`が付与されている
  - Parentがpartial moduleである場合、parentはそのpartial moduleそのものである
  - Ansectorsにutility moduleがある場合、rootへ辿った際に初めに現れるutility moduleのlineageおよび外部モジュール以外のいかなるモジュールをuseしない
  - Childrenのすべてはtest moduleである
  - Siblingsのtest moduleが自身のみである場合、parentと同一ファイル内に書かれる
  - Public useされない

## Rules

- 1モジュールのLOCは200行以内でなければならない
- 1モジュールのすべての行は100文字以内でなければならない
- すべてのモジュールは前章で定義したモジュールの一つ以上でなければならない
- すべてのモジュールはそのancestorsのすべて各々についてそのlineage・そのsiblingsのlineage間にcyclic useがあってはならない
- クレート内で定義されたシンボルを`extern`で宣言してはならない
- `impl`はその実装対象が定義されているモジュールのlineage以外で行ってはならない
- `#[macro_export]`は次以外で使ってはならない
  - root
  - rootのchildrenのutility moduleのlineage
- `#[path]`は次をすべて満たすファイル以外に対して使ってはならない
  - parentのディレクトリに配置されている
  - partial moduleである
  - parent以外のいかなるモジュールからも宣言されていない
- `include!`や手続きマクロ等によるRustコード埋込みは次をすべて満たすファイル以外に対して行ってはならない
  - `OUT_DIR`下に配置されている
  - クレート外のファイルを元に自動生成される
  - モジュールが定義されていない
  - モジュールではなく`include!`先に埋め込まれるコード片である

## Guides

以上がルールであり、これに従っていれば酷過ぎる設計にはならないと信じていますが、非形式的な部分に抜け道があったり・ルールの意図が不明であるため、本章で心得的なものを解説します。

### Coding Style

ルールではLOCや1行100文字以内という制約を課しています。
これはモジュール分割を促すためのものであり、元より本ルールはコーディングスタイルを規定するものではありません。
従って、次のようなコードを許容します。

```rs
pub fn to_linear(c:Vec4)->Vec4{c.map(|c|if c<=0.04045{c/12.92}else{((c+0.055)/1.055).powf(2.4)})}
```

ルールは許容しますが、リテラシーある者には決して受け入れられるものではないため、常識的な改行・インデントをしましょう。

### Integrator

本ルールは親子の相互依存・循環参照を許容しています。
親を子のインテグレータとして機能させる意図があります。
言い換えれば、親が子のライフタイムを管理し、子を連携して結果を出すということです。
そのため、親にはインテグレータとなる関数なりオブジェクトなり以外に、子の共通認識となる構造体なり列挙型なりを定義します。

```rs
// audio/decoder.rs
use super::Sound;

pub fn decode(data: &[u8]) -> Sound { /* ... */ }

// audio/mixer.rs
use super::Sound;

pub struct Mixer { /* ... */ }

impl Mixer {
    pub fn push(&mut self, sound: Sound) { /* ... */ }
}

// audio.rs
mod decoder;
mod mixer;

pub struct Sound {
    pub rate: u32,
    pub samples: Vec<f32>,
}

pub struct Audio {
    mixer: mixer::Mixer,
}

impl Audio {
    pub fn play(&mut self, data: &[u8]) {
        let sound = decoder::decode(data);
        self.mixer.push(sound);
    }
}
```

このように親に定義すべきものは多く、中規模以上のプログラムではLOC 200行以内という制約にすぐ引っ掛かり得ます。
その場合はpartial moduleやutility moduleを使いましょう。

### Layering

Cyclic useに関する制約は関心の分離を促すためのものです。
ライブラリを使うようにuseさせる意図があります。
Webサービス開発におけるレイヤードアーキテクチャを想像すると分かりやすいかもしれません。
例えば、ゲーム開発であれば次のように設計すると良いでしょう。

```rs
// main.rs

// プラグインシステム。game, platformをuseする
mod plugin;
// ゲームロジック。platformをuseする
mod game;
// OSとの仲介。ウィンドウとかオーディオとか
mod platform;

fn main() {
    // 1. プラグインシステムを嚙ませたゲームロジックをプラットフォームに渡す
    // 2. プラットフォーム->ゲームロジック->プラグインシステムとコールバック
    // 3. プラグインシステム->ゲームロジック->プラットフォームと結果が返る
}
```

どうしてもcyclic useが発生する場合、親あるいはutility moduleに仲介となる型を定義して親側でインテグレーションすると良いでしょう。
型変換が必要ですし、DRY原則に反しているようにも思えますが、スパゲッティになるよりマシです。

### Granularity

ルールでは何を単位にモジュール分割すれば良いか定義されていません。
ドメインを単位にモジュール分割しましょうと言えますが、これを非形式的であっても明文化することは困難であります。
ルールに従っていれば、明確に駄目な分割が制約に引っ掛かりはします。
が、例えば次のようなコードは許容されます。

```rs
// audio.rs
pub fn decode_ogg(data: &[u8]) -> (u16, u32, Vec<i16>) { /* ... */ }

// util.rs
pub mod audio;

pub fn decode_png(data: &[u8]) -> (u32, u32, Vec<u8>) { /* ... */ }
pub fn encode_png(w: u32, h: u32, data: &[u8]) -> Vec<u8> { /* ... */ }

pub fn encode_ogg(ch: u16, rate: u32, samples: &[i16]) -> Vec<u8> { /* ... */ }
```

正直なところ、LOC 100行であっても多いと思うので、ファイル分割を恐れずに「何に対するコードか」「何を主体にしているか」を意識して、その一つを単位に分割すると良いでしょう。
状態の多いソフトウェアでは、1オブジェクトおよびそのフィールドの型・そのシグネチャに現れる型のみを1モジュールに書くようにすると良いかもしれません。
