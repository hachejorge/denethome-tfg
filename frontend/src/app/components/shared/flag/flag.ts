import { Component, Input } from '@angular/core';

@Component({
  selector: 'app-flag',
  standalone: true,
  template: `
    <span
      [class]="'fi fis fi-' + countryCode.toLowerCase()"
      [style.width.px]="size"
      [style.height.px]="size"
      [style.fontSize.px]="size"
      [style.borderRadius.px]="size"
      [style.overflow]="'hidden'"
      [style.display]="'block'"
      [style.flexShrink]="0"
      [style.filter]="'saturate(0.8) brightness(1.0)'"
      [title]="countryCode.toUpperCase()"
    ></span>
  `,
})
export class FlagComponent {
  @Input({ required: true }) countryCode!: string;
  @Input() size: number = 24;
}
