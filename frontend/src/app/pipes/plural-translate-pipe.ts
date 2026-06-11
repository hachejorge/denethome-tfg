import { Pipe, PipeTransform } from '@angular/core';
import { TranslateService } from '@ngx-translate/core';

@Pipe({ name: 'pluralTranslate', standalone: true, pure: false })
export class PluralTranslatePipe implements PipeTransform {
  constructor(private translate: TranslateService) {}

  transform(count: number | undefined | null, baseKey: string): string {
    const n = count ?? 0;
    const key = n === 1 ? `${baseKey}_ONE` : `${baseKey}_OTHER`;
    return `${n} ${this.translate.instant(key)}`;
  }
}
