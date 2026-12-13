ניגון | Windows 10/11 x64
אם קובץ זה נפתח אוטומטית, יש לחלץ את כל החבילה לתיקייה עם הרשאת כתיבה ולוודא שיש מספיק מקום פנוי.
יש לחלץ את כל התיקייה ולהפעיל את Nigun.exe. יש להשאיר את התיקייה bin לצדו.
הממשק נפתח בדפדפן ברירת המחדל. השמירה מתבצעת בתיקיית ההורדות לפי הגדרות הדפדפן.
יש לבדוק את פרטי השיר לפני הורדה. השם עשוי להיות משוער מכותרת הסרטון.
לחיתוך פתחו את סעיף החיתוך ומלאו דקות ושניות. החיתוך נעשה לאחר הורדת המקור.
פתיחה ישירה זמינה רק כשיש זרם מתאים ואינה מבצעת המרה.
יש לסגור את הלשונית בסיום. השירות המקומי ייסגר אוטומטית לאחר כמה דקות ללא פעילות.
גרסה עצמאית בהשראת מנהל ההורדות של מרדכי פ׳.
Components and sources:
https://github.com/yt-dlp/yt-dlp/releases/latest
https://github.com/denoland/deno/releases/latest
https://www.gyan.dev/ffmpeg/builds/ (essentials, GPL, https://ffmpeg.org/releases/)
Build on Windows from source: go build -ldflags="-H windowsgui" -o ../Nigun.exe main.go hide_windows.go unpack.go playlist.go
