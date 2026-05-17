# port-scanner

go ile yazilmis kucuk bir tcp port tarayicidir. nmap'i acmak istemediginiz `bu raspberry pi'da hangi portlar acik` tarzi durumlar icin.

## uyari (cidden)

**sadece sahip oldugun veya yazili izinin oldugu hostlari tara.** baska bir agi/sunucuyu izinsiz taramak bircok ulkede suctur. ben kendi makinemde, kendi homelab'imda kullanmak icin yazdim.

## ozellikler

- saf tcp connect tarama (raw socket gerektirmez, root gerekmez)
- goroutine worker pool ile esit anli baglanti (default 100)
- esnek port araligi: `22`, `1-1024`, `22,80,443`, `1-100,8080` hepsi calisir
- yaygin servisleri tanir (ssh, http, postgres, redis vs)
- ctrl+c ile temiz iptal
- timeout ayarlanabilir

## kurulum

```bash
git clone https://github.com/bsyilmaz/port-scanner.git
cd port-scanner
go build -o portscan ./cmd/portscan
```

## kullanim

```bash
# default: ilk 1024 port
portscan --host 192.168.1.10

# tek bir port
portscan --host 192.168.1.10 -p 22

# birden fazla / aralik
portscan --host 192.168.1.10 -p 22,80,443,8000-9000

# daha hizli ve daha kisa timeout
portscan --host 192.168.1.10 -c 500 -t 500ms

# kapali portlari da goster (loglama amacli)
portscan --host 192.168.1.10 --all
```

## ornek cikti

```
$ portscan --host 192.168.1.10 -p 1-1024
host: 192.168.1.10
taranan port sayisi: 1024

     22/tcp  open    ssh                   (12ms)
     80/tcp  open    http                  (8ms)
    443/tcp  open    https                 (9ms)
   5432/tcp  open    postgres              (11ms)

ozet: 4 acik, 1020 kapali (toplam 1024)
```

## proje yapisi

```
cmd/portscan/         # main, wiring
internal/
├── config/           # flag parsing
├── portrange/        # "1-1024,8080" gibi ifadeleri []int'e cevirir
├── scanner/          # tcp probe + worker pool + servis isimleri
└── report/           # cikti formatlama
```

`portrange` paketini ayri tutmamin sebebi: parsing logic test edilmesi en kolay parca, tek basina alip kullanilabilir.

## sinirlar (bilerek)

- sadece tcp. udp ekleyince api'yi ayri tutmak zor olur, simdilik kapsam disinda.
- "kapali" demek aslinda "baglanamadi" demek — filtre edilmis (iptables drop) ile gercekten kapali ayni gozukur.
- service detection sadece port -> isim haritasi. banner grabbing yok.

## lisans

MIT
