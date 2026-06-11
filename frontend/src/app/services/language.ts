import { inject, Injectable } from '@angular/core';
import { TranslateService } from '@ngx-translate/core';

@Injectable({ providedIn: 'root' })
export class LanguageService {
  private readonly translate = inject(TranslateService);
  private readonly STORAGE_KEY = 'lang';
  private readonly FALLBACK = 'es';

  init(): void {
    const browserLang = this.translate.getBrowserLang();
    const saved =
      localStorage.getItem(this.STORAGE_KEY) ??
      (browserLang?.startsWith('en') ? 'en' : this.FALLBACK);

    this.translate.setDefaultLang(this.FALLBACK);
    this.translate.use(saved);
  }

  setLanguage(lang: string): void {
    this.translate.use(lang);
    localStorage.setItem(this.STORAGE_KEY, lang);
  }

  getCurrentLang(): string {
    return this.translate.currentLang ?? this.FALLBACK;
  }
}
