<p align="center"><img src="winres/ikona.png" width="96" alt="ikona"></p>

# Novčane kazne BiH (Windows aplikacija)

**Šifrarnik za uplate novčanih kazni u BiH** je mala Windows aplikacija za šalterske službenike koja na osnovu opštine, grada ili kantona odmah prikazuje sve potrebne podatke za popunjavanje uplatnice za novčanu kaznu po prekršajnom nalogu u **Federaciji BiH, Republici Srpskoj i Brčko distriktu.**

<p align="center"><img src="docs/snimak.png" width="90%" alt="Pretraga: Tuzla"></p>

## Glavne funkcije
* **Jedno polje za pretragu:** aplikacija se otvara sa velikim poljem za pretragu u kojem je kursor već spreman. Kuca se bilo šta – *Tuzla*, *Banja Luka*, *Brčko*, *TK*, *KS*, *K10*, *kanton 9* (ili samo *9* – tada prvo opštine sa tom šifrom, pa kanton i sve njegove opštine), *FUP*, *MUP RS*, šifra opštine (*01028* ili samo *028*), dio računa (*132-100*) ili vrsta prihoda (*723117*) – i rezultati se pojavljuju odmah, dok se kuca.
* **Pametna pretraga:** ne zavisi od velikih/malih slova, kvačica (*Siroki* = *Široki*, *Medjugorje* = *Međugorje*) ni pisma (*Бања Лука* = *Banja Luka*), a podnosi i greške u kucanju (*Tulza*, *Bijeljna*). Isti nazivi u oba entiteta (Kupres, Novi Grad, Trnovo, šifra 094...) prikazuju se jedan pored drugog sa oznakom **FBiH** / **RS**.
* **Gotove uplatnice:** za svaku opštinu prikazuje se po jedna kartica za svaki organ koji je mogao izdati nalog (npr. u FBiH: *kantonalni organ*, *federalni organ*, *opštinski organ*), sa svim poljima uplatnice. Ispod naziva organa stoje najčešći primjeri takvih kazni (npr. *brzina, pojas, mobitel*), pa službenik odmah izabere pravu karticu.
* **Šifre opština kao u softveru pošte:** 5 cifara – `00` + šifra za RS (Doboj `00028`), `01` + šifra za FBiH (Tomislavgrad `01028`), `02` za Brčko (`02099`). Kratka šifra (`028`) prikazuje opštine iz oba entiteta.
* **Klik = kopiraj:** klik na račun, šifru ili vrstu prihoda kopira vrijednost (račun se kopira kao 16 cifara, bez crtica).
* **Upozorenja tamo gdje treba:** razlike u pravilima su istaknute (u FBiH opština = mjesto prekršaja, u RS = prebivalište uplatioca; nepotvrđen račun Brčko distrikta; Grad Sarajevo i Grad Istočno Sarajevo nemaju vlastitu šifru – prikazuju se opštine koje ih čine...). Napomena da uvijek važi nalog stoji stalno u donjoj traci.
* **Informacije:** dugme u gornjoj traci (ili `F1`) otvara osnovne podatke za uplatu po nivoima vlasti – FBiH, RS i Brčko distrikt, svaki u svojoj boji – i izvore podataka.
* **Tastatura:** `↑` `↓` izbor rezultata, `PgUp` `PgDn`, `Esc` briše pretragu (ili zatvara Informacije), `Ctrl+A`, `F1` informacije, `F5` ažuriranje baze.
* **Automatsko ažuriranje baze:** jednom dnevno, pri prvom pokretanju, aplikacija u pozadini provjerava da li na GitHubu postoji nova verzija baze i preuzima je. Ako nema interneta, radi dalje sa posljednjom sačuvanom (ili ugrađenom) bazom.
* **Bez instalacije i zavisnosti:** jedan `.exe` (32-bitni) koji radi na **Windowsu 7, 8, 8.1, 10 i 11** (32 i 64 bit), bez .NET-a, Jave ili bilo kakvih dodatnih biblioteka.

## Preuzimanje i pokretanje
1. Preuzeti `NovcaneKazne.exe` sa stranice [Releases](../../releases/latest).
2. Pokrenuti. Instalacija nije potrebna – fajl se može staviti na Desktop ili na mrežni disk.

Aplikacija sprema samo preuzetu bazu i veličinu prozora u `%LOCALAPPDATA%\NovcaneKazne`. Ne šalje nikakve podatke i ne prikuplja analitiku; jedina mrežna komunikacija je preuzimanje `baza.json` i `baza.json.sig` sa GitHuba (poštuje proxy podešen u Windowsu / Internet Options).

> Windows SmartScreen može pri prvom pokretanju upozoriti da je aplikacija nepoznata (nema plaćeni potpis koda): *Više informacija → Ipak pokreni*.

## Ažuriranje baze (bez novog izdanja aplikacije)
Svi podaci su u **`podaci/baza.json`**. Fajl je potpisan (RSA-3072 + SHA-256), a javni ključ je ugrađen u aplikaciju (`baza/potpis.go`). Aplikacija preuzima bazu samo ako je **potpis ispravan** i **verzija veća** od one koju već ima, tako da niko ne može podmetnuti izmijenjene račune niti vratiti stariju bazu.

Postupak kad se podaci promijene (npr. kvartalne izmjene računa u FBiH):

1. Izmijeniti `podaci/baza.json` i **povećati `"verzija"`** (npr. `2` → `3`) i `"datum"` (format `DD-MM-GGGG`, npr. `"15-01-2027"`). Šifre opština su 5-cifrene (`00…` RS, `01…` FBiH, `02…` Brčko); grad bez vlastite šifre ima `"sifra": ""` i listu `"sastav"` sa opštinama koje ga čine. Fajl čuvati kao UTF-8 bez BOM-a.
2. Potpisati (potreban [Go](https://go.dev/dl/) i privatni ključ):
   ```
   go run ./alati/potpis potpisi
   ```
   Alat prije potpisivanja provjerava cijelu bazu: **kontrolni broj svakog računa** (ISO 7064 MOD 97 – greška u jednoj cifri se odmah otkrije), format šifri opština i vrsta prihoda, duple šifre i obavezna polja. Neispravna baza se ne potpisuje.
3. Commit + push `baza.json` i `baza.json.sig` na granu `main`.

Sve aplikacije će novu bazu preuzeti pri prvom pokretanju narednog dana (ili odmah na `F5` / *Ažuriraj bazu*). GitHub Actions na svakom pushu provjerava potpis i da je verzija povećana.

**Privatni ključ** se po defaultu čita iz `%USERPROFILE%\.novcane-kazne-signing\baza_private_key.pem` (može i `-kljuc putanja`). Nikad ga ne stavljati u repozitorij. Novi par ključeva: `go run ./alati/potpis kljuc` – zatim zamijeniti `JavniKljuc` u `baza/potpis.go`, ponovo potpisati bazu i izdati novu verziju aplikacije (stare verzije aplikacije tada više ne prihvataju nove baze).

Adresa sa koje aplikacija preuzima bazu je u `azuriranje/azuriranje.go` (`URLBaze`).

## Nova verzija aplikacije
Promijeniti broj u fajlu **`VERZIJA`** (npr. `1.0.1`) i pushati na `main` – GitHub Actions (`release.yml`) sam napravi `.exe` i objavi release `v1.0.1` sa `NovcaneKazne.exe` i `SHA256SUMS.txt`. Na svaki push (`build.yml`) se pokreću testovi, provjera baze, build i kratak test pokretanja na Windowsu sa snimcima ekrana (artefakt `snimci-ekrana`).

## Build
```
alati/build.sh            # → dist/NovcaneKazne.exe  (Linux/macOS/Git Bash)
```
ili na Windowsu: `set GOOS=windows& set GOARCH=386& go build -ldflags "-H windowsgui" -o NovcaneKazne.exe ./app`

* **Za Windows 7 obavezno Go 1.20.x** (Go 1.21+ više ne podržava Windows 7). CI koristi Go 1.20.14.
* `app/rsrc_windows_*.syso` (ikona, manifest za Windows 7–11, DPI, verzija) su u repozitoriju; regeneriše ih `alati/resursi.sh` (potreban `binutils-mingw-w64`). Ikonu crta `alati/ikona/generisi.py`.
* Testovi: `go test ./...`

## Struktura
| Folder | Sadržaj |
|---|---|
| `podaci/` | `baza.json` + `baza.json.sig` – baza koja se ugrađuje u .exe i objavljuje za ažuriranje |
| `baza/` | model, provjera, potpis, pretraga i priprema prikaza (sva logika "šta ide u koje polje") |
| `azuriranje/` | preuzimanje sa GitHuba, provjera potpisa/verzije, lokalni keš |
| `app/` | Windows GUI (čisti Win32 API, bez frameworka) |
| `alati/potpis/` | provjera i potpisivanje baze, pravljenje ključeva |
| `winres/` | ikona, manifest i resursi za .exe |

## Izvori podataka
Podaci su preuzeti iz dokumenta *Uplate novčanih kazni (prekršajni nalozi) u BiH*, usklađenog sa propisima zaključno sa novembrom 2026. (Pravilnik o načinu uplate javnih prihoda FBiH zaključno sa Sl. novinama FBiH 84/26, Naredba o uplaćivanju RS sa izmjenom Sl. glasnik RS 40/26, Odluka o uplatnim računima Brčko distrikta sa izmjenama Sl. glasnik BD 21/26 i 25/26). **Ako se podaci na prekršajnom nalogu razlikuju od podataka u aplikaciji, uvijek važi nalog.**

---

# ENGLISH

**Uplate novčanih kazni BiH** is a small, dependency-free Windows app (Windows 7–11, single 32-bit `.exe`) for post-office counter clerks. Type a municipality, city, canton, municipality code or part of an account number into one big search box and it instantly shows ready-to-copy payment-slip data (recipient account, bank, revenue type, municipality code, budget organisation, reference number) for fines in the Federation of BiH, Republika Srpska and Brčko District – one card per issuing authority. Search is case-, diacritic-, script- (Cyrillic/Latin) and typo-tolerant.

The data lives in `podaci/baza.json`, signed with RSA-3072/SHA-256; the public key is embedded in the app. Once a day on first launch the app fetches the JSON and signature from this repository and accepts it only if the signature is valid and the version is higher (no rollback). To update: edit the JSON, bump `verzija`, run `go run ./alati/potpis potpisi` (validates every account's ISO 7064 MOD 97 check digits before signing) and push to `main`. To release the app, bump `VERZIJA` – GitHub Actions builds with Go 1.20.14 (last Go release supporting Windows 7) and publishes the release.

Source code is MIT licensed.
