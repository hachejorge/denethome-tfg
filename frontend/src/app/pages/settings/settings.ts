import { Component, computed, inject, OnInit, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { TranslatePipe } from '@ngx-translate/core';
import { Settings } from '@/app/models/settings';
import { SettingsService } from '@/app/services/settings';
import { NotificationService } from '@/app/services/notifications';
import { TooltipComponent } from '@/app/components/shared/tool-tip/tool-tip.component';
import { LanguageService } from '@/app/services/language';

@Component({
  selector: 'app-settings',
  imports: [TranslatePipe, FormsModule, TooltipComponent],
  styleUrls: ['./settings.css'],
  template: `
    <div class="flex gap-4 h-full min-h-0">
      <div class="glass-card w-full flex flex-col gap-4 min-h-0 overflow-y-auto">
        <h1 class="text-2xl font-bold shrink-0">{{ 'SETTINGS.TITLE' | translate }}</h1>

        <div>
          <h2 class="text-lg font-semibold mb-3">{{ 'SETTINGS.NOTIFICATIONS' | translate }}</h2>
          <hr class="opacity-20" />
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-8">
          <!-- ── Methods column ── -->
          <div class="flex flex-col gap-4">
            <h3 class="text-base font-semibold">{{ 'SETTINGS.METHODS' | translate }}</h3>

            <!-- EMAIL -->
            @if (email(); as emailSetting) {
              <div class="flex flex-col gap-2">
                <label class="custom-checkbox gap-2">
                  <input
                    type="checkbox"
                    [checked]="emailSetting.Enabled"
                    (change)="setEmailEnabled($any($event.target).checked)"
                  />
                  <span class="checkbox-box"><i class="fa-solid fa-check"></i></span>
                  <span class="text-sm font-medium">{{ 'SETTINGS.EMAIL' | translate }}</span>
                </label>
                <div class="flex flex-col gap-1 pl-7">
                  <span class="input-label">{{ 'SETTINGS.EMAIL_DIRECCTION' | translate }}</span>
                  <input
                    type="email"
                    class="custom-input"
                    [disabled]="!emailSetting.Enabled"
                    [value]="emailSetting.Value ?? ''"
                    (input)="setEmailValue($any($event.target).value)"
                    placeholder="user@example.com"
                  />
                </div>
              </div>
            }

            <!-- TELEGRAM -->
            @if (telegram(); as telegramSetting) {
              <div class="flex flex-col gap-2">
                <label class="custom-checkbox gap-2">
                  <input
                    type="checkbox"
                    [checked]="telegramSetting.Enabled"
                    (change)="setTelegramEnabled($any($event.target).checked)"
                  />
                  <span class="checkbox-box"><i class="fa-solid fa-check"></i></span>
                  <span class="text-sm font-medium">{{ 'SETTINGS.TELEGRAM' | translate }}</span>
                </label>
                <div class="flex flex-col gap-1 pl-7">
                  <div class="flex items-center gap-1">
                    <span class="input-label">{{ 'SETTINGS.TELEGRAM_CHAT_ID' | translate }}</span>
                    <app-tooltip translateKey="SETTINGS.TELEGRAM_CHAT_ID_TOOLTIP">
                      <i
                        class="fa-solid fa-circle-info text-sm w-5 shrink-0 text-center hover:cursor-pointer"
                      ></i>
                    </app-tooltip>
                  </div>
                  <input
                    type="text"
                    class="custom-input"
                    [disabled]="!telegramSetting.Enabled"
                    [value]="telegramSetting.Value ?? ''"
                    (input)="setTelegramValue($any($event.target).value)"
                    placeholder="-100123456789"
                  />
                </div>
              </div>
            }
          </div>

          <!-- ── Alerts column ── -->
          <div class="flex flex-col gap-4">
            <h3 class="text-base font-semibold">{{ 'SETTINGS.ALERTS' | translate }}</h3>
            <div class="flex flex-col gap-3">
              @for (alert of settings().AlertSettings; track alert.Type) {
                <label class="custom-checkbox gap-2">
                  <input
                    type="checkbox"
                    [checked]="alert.Enabled"
                    (change)="setAlertEnabled(alert.Type, $any($event.target).checked)"
                  />
                  <span class="checkbox-box"><i class="fa-solid fa-check"></i></span>
                  <span class="text-sm">{{
                    'SETTINGS.ALERTS_OPTIONS.' + alert.Type.toUpperCase() | translate
                  }}</span>
                </label>
              }
            </div>
          </div>
        </div>

        <div class="flex justify-end">
          <button
            (click)="save()"
            class="flex items-center gap-2 bg-(--primary-semilight-color) px-5 py-2 rounded-lg text-sm font-semibold
                     hover:bg-(--primary-color) hover:cursor-pointer hover:rounded-2xl active:scale-95 transition-all"
            [disabled]="isLoadingSave()"
          >
            @if (isLoadingSave()) {
              <i class="fa-solid fa-spinner fa-spin"></i>
              {{ 'DEVICES.EDIT.SAVING' | translate }}
            } @else {
              <i class="fa-solid fa-floppy-disk"></i>
              {{ 'DEVICES.EDIT.SAVE' | translate }}
            }
          </button>
        </div>

        <div>
          <h2 class="text-lg font-semibold mb-3">{{ 'SETTINGS.LANGUAGE' | translate }}</h2>
          <hr class="opacity-20" />
        </div>

        <p class="text-sm opacity-75 -mt-1">{{ 'SETTINGS.LANGUAGE_SUBTITLE' | translate }}</p>

        <div class="lang-grid">
          @for (lang of languages; track lang.code) {
            <label class="lang-option">
              <input
                type="radio"
                name="lang"
                [value]="lang.code"
                [checked]="currentLang() === lang.code"
                (change)="setLanguage(lang.code)"
              />
              <div class="lang-card">
                <div class="check-badge">
                  <i class="fa-solid fa-check" style="font-size:9px"></i>
                </div>
                <span class="fi fis lang-flag" [class]="'fi-' + lang.flag"></span>
                <span class="lang-label">{{ lang.label }}</span>
                <span class="lang-code">{{ lang.code.toUpperCase() }}</span>
              </div>
            </label>
          }
        </div>
      </div>
    </div>
  `,
})
export class SettingsComponent implements OnInit {
  readonly notificationSvc = inject(NotificationService);
  readonly langSvc = inject(LanguageService);
  settingsService = inject(SettingsService);

  currentLang = signal<string>(this.langSvc.getCurrentLang());

  languages = [
    { code: 'es', label: 'Español', flag: 'es' },
    { code: 'en', label: 'English', flag: 'gb' },
  ];

  settings = signal<Settings>({
    AlertSettings: [],
    NotificationSettings: [],
  });

  isLoadingSave = signal<boolean>(false);

  email = computed(() => this.settings().NotificationSettings.find((n) => n.Type === 'email'));

  telegram = computed(() =>
    this.settings().NotificationSettings.find((n) => n.Type === 'telegram'),
  );

  ngOnInit(): void {
    this.settingsService.getSettings().subscribe((data) => {
      this.settings.set(data);
    });
  }

  setEmailEnabled(value: boolean): void {
    this.settings.update((s) => ({
      ...s,
      NotificationSettings: s.NotificationSettings.map((n) =>
        n.Type === 'email' ? { ...n, Enabled: value } : n,
      ),
    }));
  }

  setEmailValue(value: string): void {
    this.settings.update((s) => ({
      ...s,
      NotificationSettings: s.NotificationSettings.map((n) =>
        n.Type === 'email' ? { ...n, Value: value } : n,
      ),
    }));
  }

  setTelegramEnabled(value: boolean): void {
    this.settings.update((s) => ({
      ...s,
      NotificationSettings: s.NotificationSettings.map((n) =>
        n.Type === 'telegram' ? { ...n, Enabled: value } : n,
      ),
    }));
  }

  setTelegramValue(value: string): void {
    this.settings.update((s) => ({
      ...s,
      NotificationSettings: s.NotificationSettings.map((n) =>
        n.Type === 'telegram' ? { ...n, Value: value } : n,
      ),
    }));
  }

  setAlertEnabled(type: string, value: boolean): void {
    this.settings.update((s) => ({
      ...s,
      AlertSettings: s.AlertSettings.map((a) => (a.Type === type ? { ...a, Enabled: value } : a)),
    }));
  }

  save(): void {
    this.isLoadingSave.set(true);
    this.settingsService.updateSettings(this.settings()).subscribe({
      next: () => {
        this.notificationSvc.show('SETTINGS.SAVE', 'positive');
        this.isLoadingSave.set(false);
      },
      error: () => {
        this.notificationSvc.show('SETTINGS.SAVE_ERROR', 'negative');
        this.isLoadingSave.set(false);
      },
    });
  }

  setLanguage(lang: string): void {
    this.langSvc.setLanguage(lang);
    this.currentLang.set(lang);
  }
}
