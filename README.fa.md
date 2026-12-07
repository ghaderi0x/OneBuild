<div align="center">

<img src="docs/banner.svg" alt="وان‌بیلد — ساخت برنامه‌ی Flutter برای همه‌ی پلتفرم‌ها، از هر کامپیوتری، بدون نیاز به مک" width="100%">

<br>

**برنامه‌ی Flutter خود را برای Android، iOS، Web، Windows، Linux و macOS بسازید ــ<br>از هر کامپیوتری، بدون مک و بدون نصب ابزارهای ساخت.**

<br>

[![Latest release](https://img.shields.io/github/v/release/ghaderi0x/onebuild?include_prereleases&style=for-the-badge&color=6366f1&label=release)](https://github.com/ghaderi0x/onebuild/releases/latest)
[![License: MIT](https://img.shields.io/github/license/ghaderi0x/onebuild?style=for-the-badge&color=22d3ee)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev)
[![Zero dependencies](https://img.shields.io/badge/dependencies-stdlib%20only-brightgreen?style=for-the-badge)](#privacy)
[![Platforms](https://img.shields.io/badge/runs%20on-Windows%20%7C%20macOS%20%7C%20Linux-informational?style=for-the-badge)](#install)

**[English](README.md) · [فارسی](README.fa.md)**

[**نصب**](#install) &nbsp;•&nbsp; [**شروع سریع**](#quickstart) &nbsp;•&nbsp; [**حریم خصوصی**](#privacy) &nbsp;•&nbsp; [**به‌روزرسانی**](#update) &nbsp;•&nbsp; [**پرسش‌های متداول**](#faq)

</div>

<br>

<div dir="rtl" align="right">

<a id="what"></a>
## ✨ وان‌بیلد چیست؟

اگر با ویندوز یا لینوکس برنامه‌ی Flutter می‌نویسید، نمی‌توانید نسخه‌ی iOS را روی همان سیستم بسازید؛ چون Xcode فقط روی macOS اجرا می‌شود. خریدن یک مک فقط برای ساختن خروجی iOS، برای برنامه‌نویس‌های مستقل و تیم‌های کوچک هزینه‌ی سنگینی است.

**وان‌بیلد (OneBuild) این مشکل را حل می‌کند.** یک برنامه‌ی کوچک و مستقل است که **GitHub Actions** ــ از جمله سرورهای واقعی **macOS** خودِ گیت‌هاب ــ را به کارخانه‌ی ساخت شخصی شما تبدیل می‌کند. در ترمینال به چند سؤال کوتاه جواب می‌دهید؛ بقیه‌ی کارها را وان‌بیلد انجام می‌دهد: پروژه را آپلود می‌کند، ساخت را شروع می‌کند، منتظر می‌ماند و در پایان فایل‌های آماده‌ی `.apk`، `.aab`، `.ipa`، `.exe` یا نسخه‌ی وب را در یک پوشه روی کامپیوتر شما می‌گذارد.

</div>

<div align="center">

<img src="docs/screen.png" alt="وان‌بیلد در ترمینال: از پروژه‌ی Flutter تا APK/IPA با چند پرسش ساده" width="720">

</div>

<div dir="rtl" align="right">

| | بدون وان‌بیلد | با وان‌بیلد |
| :-- | :-- | :-- |
| 🍎 ساخت iOS روی ویندوز/لینوکس | ❌ ممکن نیست | ✅ ممکن است، روی سرورهای macOS گیت‌هاب |
| 🧰 ابزارهای لازم روی سیستم | Flutter + Xcode + Android Studio | ✅ هیچ‌چیز، سرورهای گیت‌هاب همه را دارند |
| 🚀 ساخت چند پلتفرم | یکی‌یکی و دستی | ✅ همه‌ی هدف‌ها هم‌زمان |
| 💸 هزینه | یک مک (حدود ۱۰۰۰ دلار یا بیشتر) | دقیقه‌های GitHub Actions (سهمیه‌ی رایگان، [پرسش‌های متداول](#faq) را ببینید) |

---

## 📚 فهرست مطالب

- [ویژگی‌های برجسته](#highlights)
- [وان‌بیلد چطور کار می‌کند؟](#how)
- [کد شما، داده‌ی شما، گیت‌هاب شما (حریم خصوصی)](#privacy)
- [نصب](#install)
- [شروع سریع](#quickstart)
- [راهنمای گام‌به‌گام](#guide)
- [به‌روزرسانی وان‌بیلد](#update)
- [ساخت iOS امضاشده و گرفتن گواهی بدون مک](#ios)
- [همه‌ی دستورها](#commands)
- [داده‌ها کجا ذخیره می‌شوند؟](#storage)
- [پرسش‌های متداول و رفع مشکل](#faq)
- [ساخت از روی سورس](#source)
- [مشارکت و انتشار نسخه‌ی جدید](#contributing)
- [مجوز](#license)

---

<a id="highlights"></a>
## 🌟 ویژگی‌های برجسته

<table>
<tr>
<td width="50%" valign="top">

<b>🎯 پروژه‌شناس</b><br>
نسخه‌ی درست Flutter را از <code>.fvmrc</code> و <code>pubspec.yaml</code> تشخیص می‌دهد، برنامه‌ی شما را در زیرپوشه‌ها (مونوریپو) پیدا می‌کند، از flavor و <code>--dart-define</code> پشتیبانی می‌کند، در صورت نیاز <code>build_runner</code> را اجرا می‌کند و پوشه‌ی پلتفرم‌های ناقص را روی سرور می‌سازد.

</td>
<td width="50%" valign="top">

<b>🔒 حریم خصوصی از پایه</b><br>
نه سرور دارد، نه حساب کاربری، نه ردیابی. کد شما فقط به مخزن <i>خودتان</i> در گیت‌هاب می‌رود. <a href="#privacy">بیشتر بخوانید ←</a>

</td>
</tr>
<tr>
<td valign="top">

<b>📱 ساخت واقعی iOS بدون مک</b><br>
خروجی <code>.ipa</code> بدون امضا بدون هیچ تنظیمی، یا <code>.ipa</code> کاملاً <b>امضاشده</b>. وان‌بیلد حتی درخواست گواهی اپل را هم روی ویندوز و لینوکس برایتان می‌سازد.

</td>
<td valign="top">

<b>🧠 وقتی ساخت خطا می‌دهد کمک می‌کند</b><br>
بخشی از لاگ را که <i>دقیقاً اطراف خطای اصلی</i> است نشان می‌دهد، برای مشکلات رایج راهنمایی می‌دهد و می‌تواند گزارش خطا را به‌صورت PDF ذخیره کند.

</td>
</tr>
<tr>
<td valign="top">

<b>⚡ بدون وابستگی</b><br>
فقط یک فایل اجرایی که تنها با کتابخانه‌ی استاندارد Go نوشته شده. چیزی برای نصب و تنظیم نیست.

</td>
<td valign="top">

<b>🔄 همیشه به‌روز</b><br>
هر بار که اجرا می‌شود نسخه‌ی جدید را بررسی می‌کند و با یک دستور (و راستی‌آزمایی checksum) خودش را به‌روز می‌کند.

</td>
</tr>
</table>

---

<a id="how"></a>
## ⚙️ وان‌بیلد چطور کار می‌کند؟

وان‌بیلد هیچ‌چیز را روی سیستم شما کامپایل نمی‌کند. فقط یک «ریموت کنترل» ساده و امن برای GitHub Actions است: کد را آپلود می‌کند، ورک‌فلو را می‌نویسد، اجرا را شروع می‌کند و خروجی‌ها را برایتان برمی‌گرداند.

</div>

```mermaid
flowchart LR
    A["💻 کامپیوتر شما<br/>پروژه‌ی Flutter"] -->|"۱ · onebuild build"| B["🧙 OneBuild CLI<br/>چند پرسش کوتاه"]
    B -->|"۲ · آپلود کد +<br/>ساخت ورک‌فلو"| C["📦 مخزن گیت‌هاب شما"]
    C -->|"۳ · شروع اجرا"| D["⚙️ GitHub Actions"]

    D --> E["🤖 سرور Ubuntu<br/>Android · Web · Linux"]
    D --> F["🍎 سرور macOS<br/>iOS · macOS"]
    D --> G["🪟 سرور Windows<br/>Windows"]

    E -->|"۴ · خروجی‌ها"| H["☁️ Actions artifacts"]
    F -->|"۴ · خروجی‌ها"| H
    G -->|"۴ · خروجی‌ها"| H

    H -->|"۵ · دانلود خودکار"| I["📁 ~/OneBuild-output/<br/>.apk · .aab · .ipa · .exe · web"]

    style A fill:#1e2327,stroke:#4a5568,color:#fff
    style B fill:#6366f1,stroke:#6366f1,color:#fff
    style C fill:#24292f,stroke:#4a5568,color:#fff
    style D fill:#2b3137,stroke:#4a5568,color:#fff
    style E fill:#0d1117,stroke:#4a5568,color:#fff
    style F fill:#0d1117,stroke:#4a5568,color:#fff
    style G fill:#0d1117,stroke:#4a5568,color:#fff
    style H fill:#2b3137,stroke:#4a5568,color:#fff
    style I fill:#1e2327,stroke:#22d3ee,color:#a5f3fc
```

<div dir="rtl" align="right">

1. **دستور `onebuild build` را اجرا می‌کنید** و یک پرسش‌نامه‌ی کوتاه می‌پرسد پروژه کجاست و کدام پلتفرم‌ها را می‌خواهید.
2. **وان‌بیلد کد شما را** در مخزنی که مال خودتان است آپلود می‌کند و فایل `.github/workflows/onebuild.yml` را متناسب با انتخاب‌هایتان کنارش می‌گذارد.
3. **GitHub Actions کار را به دست می‌گیرد.** برای هر پلتفرم یک job جدا و همه هم‌زمان روی سرورهای Ubuntu، macOS و Windows خودِ گیت‌هاب اجرا می‌شوند.
4. **هر سرور برنامه‌ی شما را** با ابزارهای واقعی Flutter / Gradle / Xcode می‌سازد و خروجی را بارگذاری می‌کند.
5. **وان‌بیلد همه‌ی خروجی‌ها را** در یک پوشه‌ی زمان‌دار روی کامپیوتر شما دانلود می‌کند.

---

<a id="privacy"></a>
## 🔐 کد شما، داده‌ی شما، گیت‌هاب شما

> **ما کد، کلیدها و خروجی‌های شما را نمی‌بینیم؛ چون اصلاً «ما»یی وسط ماجرا نیست.**
> وان‌بیلد سرور، پایگاه داده، سیستم حساب کاربری و ابزار آمارگیری ندارد.
> همه‌چیز فقط بین **کامپیوتر شما** و **حساب گیت‌هاب خودتان** اتفاق می‌افتد.

| پرسش | پاسخ صادقانه |
| :-- | :-- |
| **کد منبع من را ذخیره می‌کنید؟** | **نه.** کد شما فقط در یک مخزن **داخل حساب گیت‌هاب خودتان** آپلود می‌شود. هیچ نسخه‌ای از آن به سازنده‌ی وان‌بیلد نمی‌رسد. |
| **خروجی‌های ساخت (APK، IPA و...) را ذخیره می‌کنید؟** | **نه.** خروجی‌ها را GitHub Actions می‌سازد و مستقیم روی کامپیوتر خودتان دانلود می‌شود. |
| **توکن گیت‌هاب من را ذخیره می‌کنید؟** | **نه.** توکن *رمزنگاری‌شده و فقط روی سیستم خودتان* (در `~/.onebuild/`) نگه داشته می‌شود و هر وقت بخواهید با `onebuild logout` پاک می‌شود. |
| **گواهی و رمزهای اپل من را ذخیره می‌کنید؟** | **نه.** اطلاعات امضا در **Secrets رمزنگاری‌شده‌ی GitHub Actions** مخزن خودتان می‌ماند که فقط ورک‌فلوی شما می‌خواند. کلیدهایی که `onebuild ios-cert` می‌سازد هم در یک پوشه روی کامپیوتر خودتان می‌مانند. |
| **ردیابی یا آمارگیری دارید؟** | **نه.** هیچ‌کدام وجود ندارد. |
| **وان‌بیلد به کجا وصل می‌شود؟** | فقط به **`api.github.com`** (برای ساخت مخزن، شروع ساخت، دانلود نتیجه و بررسی نسخه‌ی جدید وان‌بیلد) و سرورهای دانلود گیت‌هاب. |
| **خودم می‌توانم این را بررسی کنم؟** | **بله.** وان‌بیلد متن‌باز (MIT) است و فقط با کتابخانه‌ی استاندارد Go نوشته شده؛ هیچ بسته‌ی شخص ثالثی نیست که چیزی در آن پنهان شود. کد را بخوانید یا خودتان بسازیدش. |

**عادت‌های خوبی که کنترل را در دست شما نگه می‌دارند**

- از مخزن **خصوصی (private)** استفاده کنید؛ حالت پیش‌فرض همین است. اگر عمومی انتخاب کنید، وان‌بیلد خودکار فایل‌های keystore، `.env` و مشابه‌های حساس را آپلود نمی‌کند.
- توکن گیت‌هاب را فقط با دسترسی‌های **`repo`** و **`workflow`** بسازید و برایش تاریخ انقضا بگذارید.
- وقتی کارتان با یک پروژه تمام شد، مخزنش را در گیت‌هاب حذف کنید؛ هرچه وان‌بیلد ساخته با آن پاک می‌شود. برای پاک کردن توکن از کامپیوتر: `onebuild logout`.
- یادتان باشد که خودِ گیت‌هاب کد شما را روی سرورهایش و طبق [شرایط گیت‌هاب](https://docs.github.com/en/site-policy) پردازش می‌کند. این بهای استفاده از GitHub Actions است و **تنها** شخص ثالثِ دخیل همین است.

---

<a id="install"></a>
## 📦 نصب

یک فایل اجرایی آماده بگیرید. **به Go، Git، Flutter یا هیچ‌چیز دیگری نیاز ندارید.**

### ویندوز (PowerShell)

</div>

```powershell
# ۱) ساخت پوشه و دانلود آخرین نسخه
New-Item -ItemType Directory -Force -Path "$env:USERPROFILE\Tools\OneBuild" | Out-Null
Set-Location "$env:USERPROFILE\Tools\OneBuild"
Invoke-WebRequest -Uri "https://github.com/ghaderi0x/onebuild/releases/latest/download/onebuild-windows-amd64.exe" -OutFile "onebuild.exe"
Unblock-File -Path ".\onebuild.exe"

# ۲) افزودن به PATH (فقط در پنجره‌های جدید PowerShell اعمال می‌شود)
[Environment]::SetEnvironmentVariable("Path", "$env:Path;$env:USERPROFILE\Tools\OneBuild", "User")
```

<div dir="rtl" align="right">

PowerShell را ببندید، یک پنجره‌ی تازه باز کنید و بررسی کنید:

</div>

```powershell
onebuild version
```

<div dir="rtl" align="right">

> اگر ویندوز پنجره‌ی آبی **«Windows protected your PC»** نشان داد، روی **More info** و بعد **Run anyway** بزنید.
> برای ابزار متن‌باز بدون گواهی امضای پولی این کاملاً عادی است و فقط یک بار لازم است.

### macOS و لینوکس

| پلتفرم | فایل |
| :-- | :-- |
| macOS (Apple Silicon) | `onebuild-macos-arm64` |
| macOS (Intel) | `onebuild-macos-intel` |
| Linux (x86_64) | `onebuild-linux-amd64` |
| Linux (arm64) | `onebuild-linux-arm64` |

</div>

```bash
# نمونه برای Linux x86_64؛ نام فایل را با پلتفرم خودتان عوض کنید
curl -L -o onebuild "https://github.com/ghaderi0x/onebuild/releases/latest/download/onebuild-linux-amd64"
chmod +x onebuild
sudo mv onebuild /usr/local/bin/onebuild
onebuild version
```

<div dir="rtl" align="right">

در macOS اگر پیام «توسعه‌دهنده‌ی نامشخص» دیدید، به **System Settings ← Privacy & Security** بروید، روی **Allow Anyway** بزنید و دوباره اجرا کنید.

ترجیح می‌دهید خودتان بسازید؟ به [ساخت از روی سورس](#source) بروید.

---

<a id="quickstart"></a>
## 🚀 شروع سریع

</div>

```bash
onebuild auth login     # فقط یک بار: توکن گیت‌هاب را بچسبانید
onebuild build          # به چند پرسش جواب بدهید و خروجی‌هایتان را بگیرید
onebuild history        # فهرست ساخت‌های قبلی
```

<div dir="rtl" align="right">

کل ماجرا همین است. جزئیات را در ادامه ببینید.

---

<a id="guide"></a>
## 📖 راهنمای گام‌به‌گام

### ۱. ساخت توکن گیت‌هاب

بار اول که `onebuild build` (یا `onebuild auth login`) را اجرا کنید، وان‌بیلد یک **توکن دسترسی شخصی گیت‌هاب** می‌خواهد. با همین توکن مخزن می‌سازد و ساخت را به نیابت از شما شروع می‌کند.

1. به **https://github.com/settings/tokens/new** بروید.
2. یک نام دلخواه (مثلاً `onebuild`) و تاریخ انقضای مناسب بدهید.
3. دسترسی‌های **`repo`** و **`workflow`** را تیک بزنید.
4. روی **Generate token** بزنید و توکن را کپی کنید؛ گیت‌هاب فقط یک بار نشانش می‌دهد.
5. آن را در وان‌بیلد بچسبانید.

توکن رمزنگاری می‌شود و در `~/.onebuild/` روی سیستم خودتان می‌ماند (در ویندوز: `%USERPROFILE%\.onebuild\`). دفعه‌های بعد دیگر پرسیده نمی‌شود و هر زمان با `onebuild logout` پاک می‌شود.
کلید رمزنگاری کنار همان توکن در همان پوشه است؛ پس این روش از دیده‌شدن اتفاقی و لو رفتن ناخواسته جلوگیری می‌کند. با آن پوشه مثل هر محل نگهداری اطلاعات حساس رفتار کنید و توکن را با انقضای کوتاه بسازید.

> توکن‌های fine-grained هم کار می‌کنند، به شرط دسترسی خواندن/نوشتن به **Contents**، **Actions** و **Secrets** و اجازه‌ی ساخت مخزن. توکن‌های classic با `repo` و `workflow` ساده‌ترند.

### ۲. اجرای پرسش‌نامه

</div>

```bash
onebuild build
```

```
? Where is your Flutter project?
    1) A local folder on this computer
    2) An existing GitHub repository (already pushed)
> Enter number: 1

? Path to your Flutter project folder [.]: C:\Users\you\projects\my_app
? App name (used for labels and history) [my_app]: My App
```

<div dir="rtl" align="right">

### ۳. انتخاب منبع پروژه

- **پوشه‌ی محلی:** مسیر پوشه‌ای را بدهید که `pubspec.yaml` در آن است. وان‌بیلد:
  - یک مخزن جدید می‌سازد (نام و خصوصی/عمومی بودنش با شما)،
  - هرچه برای ساخت لازم است آپلود می‌کند و این‌ها را کنار می‌گذارد: خروجی ساخت (`build/`)، `.dart_tool/`، `Pods/`، `.gradle/`، `node_modules/`، فایل‌های مخصوص سیستم شما مثل `android/local.properties` و ورک‌فلوهایی که پروژه از قبل داشته،
  - **هیچ‌وقت پوشه‌ی شما و `.git` خودتان را تغییر نمی‌دهد**،
  - اگر مخزن عمومی باشد، keystore و `.env` را آپلود نمی‌کند،
  - اگر برنامه‌ی Flutter شما در یک زیرپوشه است (مونوریپو)، خودش پیدایش می‌کند.
- **مخزن گیت‌هاب موجود:** آدرس (یا `owner/repo`) را بدهید. وان‌بیلد به فایل‌هایتان دست نمی‌زند؛ فقط فایل ورک‌فلوی خودش را اضافه یا به‌روز می‌کند و اجرا را شروع می‌کند. اگر مخزن چند برنامه‌ی Flutter دارد، یکی را انتخاب می‌کنید.

### ۴. انتخاب خروجی‌ها

</div>

```
? Which outputs do you want to build? (comma separated numbers, e.g. 1,3)
    1) Android (.apk)
    2) Android App Bundle (.aab)
    3) iOS - unsigned build (.ipa, needs resigning)
    4) iOS - signed with your certificate (.ipa)
    5) Web
    6) Windows desktop
    7) Linux desktop
    8) macOS desktop
> Enter numbers: 1,5
```

<div dir="rtl" align="right">

هرچند مورد که بخواهید انتخاب کنید؛ هرکدام یک job جدا می‌شود و همه **هم‌زمان** ساخته می‌شوند.

بعد چند تنظیم اختیاری می‌پرسد که همه مقدار پیش‌فرض مناسب دارند:

</div>

```
? Flutter version (stable, beta, or e.g. 3.24.5) [stable]:
? Build flavor (leave empty if your app has no flavors):
? Extra `flutter build` arguments, e.g. --dart-define=ENV=prod (empty for none):
```

<div dir="rtl" align="right">

نسخه‌ی Flutter **خودکار** از `.fvmrc`، `.fvm/fvm_config.json` یا `pubspec.yaml` تشخیص داده می‌شود (پروژه‌های قدیمی که Dart را زیر ۳٫۰ محدود کرده‌اند با Flutter 3.7.12 ساخته می‌شوند). اگر از `build_runner` استفاده کنید، تولید کد پیش از ساخت اجرا می‌شود و پوشه‌ی پلتفرم‌های ناقص (مثل `linux/`) روی سرور ساخته می‌شود.

### ۵. تماشای ساخت

</div>

```
✔ Workflow started: https://github.com/you/your-repo/actions/runs/123456
⠙ Building on GitHub Actions... status: in_progress (3m12s elapsed)
```

<div dir="rtl" align="right">

ساخت یک برنامه‌ی اندروید چند دقیقه طول می‌کشد و ساخت چند پلتفرم با هم می‌تواند ۲۰ تا ۳۰ دقیقه شود، چون هر سرور گیت‌هاب ابزارهایش را از صفر نصب می‌کند. این کاملاً عادی است و می‌توانید ترمینال را باز بگذارید و سراغ کار دیگری بروید.

### ۶. گرفتن فایل‌ها

</div>

```
✔ Android (.apk)   (https://github.com/you/your-repo/actions/runs/.../job/...)
✔ Web              (...)
```

<div dir="rtl" align="right">

خروجی‌های موفق اینجا دانلود می‌شوند:

</div>

```
~/OneBuild-output/<app-name>-<timestamp>/
```

<div dir="rtl" align="right">

(در ویندوز: `%USERPROFILE%\OneBuild-output\...`) و برای هر خروجی یک زیرپوشه دارد (`app-android-apk/`، `app-web/` و...).
خروجی لینوکس به شکل `app-linux.tar.gz` و خروجی macOS به شکل `app-macos.zip` می‌رسد تا مجوزهای اجرا حفظ شود؛ پیش از اجرا آن‌ها را از حالت فشرده خارج کنید.

> **نکته‌ی اندروید:** فایل `.apk` با `flutter build apk --release` ساخته می‌شود. اگر پروژه‌ی شما با `android/key.properties` کلید انتشار (keystore) دارد، از همان استفاده می‌شود (این فایل فقط به مخزن‌های *خصوصی* آپلود می‌شود). در غیر این صورت امضای debug پیش‌فرض Flutter به کار می‌رود که برای آزمایش خوب است ولی برای انتشار در Google Play نه.

### ۷. وقتی ساخت شکست می‌خورد

برای هر job ناموفق، وان‌بیلد لاگ همان job را می‌گیرد و این‌ها را نشان می‌دهد:

- کدام job شکست خورده، به‌همراه لینک مستقیمش،
- annotationهای گیت‌هاب روی آن job (دقیق و مستقیم از Checks API خود گیت‌هاب)،
- بخشی از لاگ که **اطراف خطای اصلی** است،
- یک **راهنمایی** یک‌خطی برای مشکلات رایج: نسخه‌ی اشتباه Flutter/Dart، flavor فراموش‌شده، assets یا فایل‌های Firebase گم‌شده، ناسازگاری امضای iOS و ناهماهنگی نسخه‌ی Java/Gradle. راهنمایی‌ها فقط پیشنهادند؛ لاگ واقعی همیشه نمایش داده می‌شود و حرف آخر را می‌زند.

می‌خواهید نگهش دارید یا برای کسی بفرستید؟ وان‌بیلد می‌تواند یک **گزارش PDF از خطا** روی دسکتاپتان ذخیره کند.

---

<a id="update"></a>
## 🔄 به‌روزرسانی وان‌بیلد

**وان‌بیلد هر بار که اجرا می‌شود نسخه‌ی جدید را بررسی می‌کند.** این بررسی سریع و در پس‌زمینه با آخرین نسخه‌ی منتشرشده‌ی همین مخزن انجام می‌شود؛ اگر اینترنت نداشته باشید بی‌سروصدا رد می‌شود و هیچ دستوری را بیش از حدود دو ثانیه معطل نمی‌کند.

</div>

```
⚠ A newer version of OneBuild is available: v1.2.0 (you have v1.0.1).
? Update now? (Y/n):
```

<div dir="rtl" align="right">

- وقتی `onebuild build` را شروع می‌کنید، فقط می‌پرسد **«الان به‌روز شود؟»**؛ با زدن Enter به‌روز می‌شود.
- در دستورهای دیگر، در پایان کار یک اطلاعیه‌ی کوتاه می‌بینید.

هر زمان هم می‌توانید دستی به‌روز کنید:

</div>

```bash
onebuild update
```

<div dir="rtl" align="right">

این دستور فایل مناسب سیستم‌عامل و پردازنده‌ی شما را از آخرین نسخه‌ی گیت‌هاب دانلود می‌کند، **checksum از نوع SHA-256 را راستی‌آزمایی می‌کند** و برنامه‌ی در حال اجرا را سر جایش عوض می‌کند. نه نصب دوباره لازم است، نه دانلود دستی.
اگر به‌روزرسانی خودکار اجازه‌ی نوشتن در پوشه‌ی نصب را نداشت (مثلاً `/usr/local/bin`)، با `sudo` اجرا کنید یا فایل جدید را از [صفحه‌ی نسخه‌ها](https://github.com/ghaderi0x/onebuild/releases/latest) بگیرید.

---

<a id="ios"></a>
## 🍎 ساخت iOS امضاشده

اگر **iOS - signed** را انتخاب کنید، وان‌بیلد **Team ID** اپل و روش خروجی (`ad-hoc`، `app-store`، `development` یا `enterprise`) را می‌پرسد. بعد **پیش از شروع هر کاری** بررسی می‌کند که مخزن شما چهار Secret لازم در GitHub Actions را دارد و دقیق می‌گوید کدام کم است:

| Secret | چطور به دست می‌آید |
| :-- | :-- |
| `IOS_CERTIFICATE_BASE64` | [گرفتن گواهی بدون مک](#cert) را در ادامه ببینید. |
| `IOS_CERTIFICATE_PASSWORD` | رمزی که هنگام `onebuild ios-cert package` انتخاب می‌کنید. |
| `IOS_PROVISIONING_PROFILE_BASE64` | فایل `.mobileprovision` را از **https://developer.apple.com/account/resources/profiles/list** بگیرید و `onebuild ios-cert encode` را اجرا کنید. |
| `KEYCHAIN_PASSWORD` | یک رمز دلخواه؛ فقط از یک keychain موقتِ زمان ساخت محافظت می‌کند. |

آن‌ها را در `https://github.com/<you>/<repo>/settings/secrets/actions/new` اضافه کنید و بعد گزینه‌ی **«I've added them, check again»** را بزنید. می‌توانید هدف iOS امضاشده را رد کنید یا کل کار را لغو کنید.
هنگام ساخت، ورک‌فلوی وان‌بیلد امضای دستی کد و تنظیمات خروجی را خودکار از روی Profile شما انجام می‌دهد.

> هدف iOS **بدون امضا** اصلاً حساب اپل نمی‌خواهد، اما فایل `.ipa` آن **همین‌طوری روی دستگاه نصب نمی‌شود**؛ ابتدا باید با ابزاری مثل AltStore یا Sideloadly دوباره امضا شود.

<a id="cert"></a>
### گرفتن گواهی بدون مک

معمولاً درخواست گواهی (CSR) را مک با Keychain Access می‌سازد؛ اما CSR فقط یک قالب فایل استاندارد است، پس وان‌بیلد آن را روی هر سیستم‌عاملی می‌سازد:

</div>

```bash
onebuild ios-cert csr
```

<div dir="rtl" align="right">

1. به **https://developer.apple.com/account/resources/certificates/add** بروید و **Apple Distribution** را انتخاب کنید.
2. فایل `.certSigningRequest` که وان‌بیلد ساخته را آپلود کنید و فایل `.cer` را که اپل می‌دهد دانلود کنید.
3. `onebuild ios-cert package` را اجرا کنید، فایل `.cer` و کلید خصوصی‌تان را بدهید و یک رمز انتخاب کنید. وان‌بیلد فایل `.p12` را می‌سازد، base64 می‌کند و هر دو را ذخیره می‌کند؛ آماده‌ی `IOS_CERTIFICATE_BASE64` و `IOS_CERTIFICATE_PASSWORD`.
4. Provisioning Profile را دانلود کنید و `onebuild ios-cert encode path/to/profile.mobileprovision` را برای `IOS_PROVISIONING_PROFILE_BASE64` اجرا کنید.

این مرحله از `openssl` استفاده می‌کند (همراه Git for Windows و WSL هست و روی macOS و لینوکس از قبل نصب است). اگر پیدا نشد، وان‌بیلد دقیقاً دستورهایی را که باید خودتان اجرا کنید چاپ می‌کند.

---

<a id="commands"></a>
## 🧾 همه‌ی دستورها

</div>

```
onebuild build              Start the interactive build wizard
onebuild history            Show past builds
onebuild auth login         One time: save a GitHub token
onebuild auth logout        Remove the saved GitHub token
onebuild logout             Shortcut for 'onebuild auth logout'
onebuild auth status        Show who is logged in
onebuild ios-cert csr       Generate an Apple certificate request (no Mac needed)
onebuild ios-cert package   Package a downloaded certificate into a .p12
onebuild ios-cert encode    Base64-encode a file (e.g. a provisioning profile)
onebuild doctor             Check your local environment
onebuild update             Update OneBuild to the latest version
onebuild version            Print the version number
onebuild help               Show this list
```

<div dir="rtl" align="right">

**تاریخچه** (`onebuild history`) همه‌ی ساخت‌های قبلی را با مخزن، لینک اجرا، تاریخ و محل ذخیره‌ی خروجی‌ها نشان می‌دهد. **دکتر** (`onebuild doctor`) وضعیت git، پوشه‌ی تنظیمات، دسترسی به `api.github.com` و ورود شما را بررسی می‌کند.

---

<a id="storage"></a>
## 🗂️ داده‌ها کجا ذخیره می‌شوند؟

| مسیر | محتوا |
| :-- | :-- |
| `~/.onebuild/session.json` | نام کاربری گیت‌هاب و توکن رمزنگاری‌شده |
| `~/.onebuild/local.key` | کلید رمزنگاری محلی همان توکن |
| `~/.onebuild/history.json` | تاریخچه‌ی ساخت‌های شما |
| `~/OneBuild-output/` | خروجی‌های دانلودشده |
| `~/OneBuild-output/ios-cert/` | کلیدها، CSR و گواهی‌های ساخته‌شده با `onebuild ios-cert` |

هیچ‌کدام از این‌ها هرگز برای کسی فرستاده نمی‌شود؛ بخش [حریم خصوصی](#privacy) را ببینید.

---

<a id="faq"></a>
## ❓ پرسش‌های متداول و رفع مشکل

<details>
<summary><b>آیا اشتراک پولی گیت‌هاب لازم است؟</b></summary>
<br>

نه. مخزن‌های عمومی دقیقه‌ی رایگان Actions دارند و مخزن‌های خصوصی در طرح رایگان یک سهمیه‌ی ماهانه دارند (در زمان نوشتن، ۲٬۰۰۰ دقیقه در ماه). در مخزن‌های خصوصی گیت‌هاب دقیقه‌های macOS را ۱۰ برابر و Windows را ۲ برابر حساب می‌کند، پس jobهای iOS و macOS سهمیه را زودتر تمام می‌کنند. اعداد به‌روز را در صفحه‌ی صورتحساب گیت‌هاب ببینید.
</details>

<details>
<summary><b>پروژه‌ام ساخته نشد. دلایل رایج چیست؟</b></summary>
<br>

نسخه‌ی نادرست Flutter (در پرسش‌نامه عوضش کنید)، برنامه‌ای با flavor (نام flavor را وارد کنید)، برنامه‌ای در زیرپوشه (وان‌بیلد می‌پرسد کدام)، فایل‌های تولیدشده‌ای که commit نشده‌اند (اگر `build_runner` در وابستگی‌ها باشد وان‌بیلد اجرایش می‌کند)، وابستگی‌های path بیرون از پوشه‌ی آپلودشده (به‌جای آن پوشه‌ی والد را آپلود کنید) یا نبودن فایل‌های Firebase و assets. گزارش خطا لاگ اطراف خطا را نشان می‌دهد و اگر مشکل را بشناسد راهنمایی هم می‌دهد.
</details>

<details>
<summary><b>چرا اولین ساخت اندروید حدود ۱۰ دقیقه طول کشید؟</b></summary>
<br>

سرورهای گیت‌هاب هر بار از یک ماشین تمیز شروع می‌کنند: نصب Flutter، Gradle wrapper، اجزای Android SDK و وابستگی‌های پروژه همه از صفر انجام می‌شود. این عادی است.
</details>

<details>
<summary><b>نسخه‌ی Flutter/Xcode/Gradle از کجا می‌آید؟</b></summary>
<br>

از `subosito/flutter-action` روی سرور گیت‌هاب. وان‌بیلد نسخه را از پروژه‌ی شما (`.fvmrc`، `pubspec.yaml`) یا کانال `stable` برمی‌دارد و می‌توانید در پرسش‌نامه عوضش کنید.
</details>

<details>
<summary><b>برای مخزن شرکت یا سازمان هم کار می‌کند؟</b></summary>
<br>

بله؛ «مخزن گیت‌هاب موجود» را انتخاب کنید و مطمئن شوید توکن شما به آن دسترسی دارد.
</details>

<details>
<summary><b>می‌توانم ورک‌فلوی ساخته‌شده را ویرایش کنم؟</b></summary>
<br>

بله، یک فایل معمولی در `.github/workflows/onebuild.yml` است. اجرای دوباره‌ی `onebuild build` آن را از روی پاسخ‌های تازه‌تان دوباره می‌سازد، پس ویرایش‌های دستی از بین می‌روند. ورک‌فلو فقط وقتی اجرا می‌شود که وان‌بیلد (یا خودتان با «Run workflow» در گیت‌هاب) شروعش کند، نه با هر push.
</details>

<details>
<summary><b>آپلود با خطای دسترسی شکست خورد.</b></summary>
<br>

به احتمال زیاد توکن شما منقضی شده یا دسترسی کافی ندارد. `onebuild logout` و بعد `onebuild auth login` را با توکن تازه‌ای که `repo` و `workflow` دارد اجرا کنید.
</details>

<details>
<summary><b>وان‌بیلد چه کارهایی را نمی‌کند؟</b></summary>
<br>

در فروشگاه‌ها منتشر نمی‌کند، افزونه‌های (extension) iOS را که Provisioning Profile اضافه می‌خواهند نمی‌سازد و بسته‌های خصوصی pub را که احراز هویت می‌خواهند نصب نمی‌کند. خروجی iOS بدون امضا را باید پیش از نصب روی دستگاه دوباره امضا کرد.
</details>

---

<a id="source"></a>
## 🛠️ ساخت از روی سورس (برای برنامه‌نویس‌های Go)

فقط وقتی لازم است که بخواهید خودتان وان‌بیلد را کامپایل کنید (برای بررسی کد یا آزمودن تغییرات منتشرنشده). به [Go 1.21+](https://go.dev/dl/) و [Git](https://git-scm.com/downloads) نیاز دارید.

</div>

```bash
git clone https://github.com/ghaderi0x/onebuild
cd onebuild
go test ./...
go build -o onebuild .
./onebuild version
```

<div dir="rtl" align="right">

در ویندوز (PowerShell) از `go build -o onebuild.exe .` استفاده کنید و `.\onebuild.exe version` را اجرا کنید.

---

<a id="contributing"></a>
## 🤝 مشارکت و انتشار نسخه‌ی جدید

گزارش مشکل (Issue) و درخواست ادغام (Pull Request) خوش‌آمد است. پیش از ارسال PR لطفاً `go vet ./... && go test ./...` را اجرا کنید.
همه‌ی تعریف هدف‌ها و تولید YAML مربوط به GitHub Actions در `internal/workflow/` است، جدا از بخش‌های گیت‌هاب، آپلود، تاریخچه و رابط کاربری؛ پس پشتیبانی از فریم‌ورک دیگر یعنی فقط افزودن هدف‌های جدید در همان‌جا.

**انتشار نسخه‌ی جدید** (برای نگهدارندگان): یک تگ مثل `v1.2.0` بزنید. ورک‌فلوی انتشار تست‌ها را اجرا می‌کند، برای همه‌ی پلتفرم‌ها فایل اجرایی می‌سازد (نسخه از روی تگ گرفته می‌شود)، فایل `checksums.txt` را منتشر می‌کند و نسخه‌ی گیت‌هاب را می‌سازد. از آن پس هر وان‌بیلد نصب‌شده خودکار پیشنهاد به‌روزرسانی می‌دهد. [CHANGELOG.md](CHANGELOG.md) و [SECURITY.md](SECURITY.md) را هم ببینید.

---

<a id="license"></a>
## 📄 مجوز

MIT ــ فایل [LICENSE](LICENSE) را ببینید.

</div>

<div align="center">

<br>

ساخته‌شده با ⚡ توسط **[A.M.Ghaderi](https://github.com/ghaderi0x)** &nbsp;·&nbsp; اگر وان‌بیلد شما را از خرید مک بی‌نیاز کرد، با یک ⭐ خوشحالمان کنید

[github.com/ghaderi0x/onebuild](https://github.com/ghaderi0x/onebuild)

</div>
