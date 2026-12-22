import { ChangeDetectionStrategy, Component, input } from '@angular/core';

type ButtonType = 'button' | 'submit' | 'reset';
type ButtonSize = 'default' | 'compact';
type ButtonVariant = 'primary' | 'secondary' | 'on-brand';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: {
    '[class.button-host-block]': 'block()',
  },
  selector: 'app-button',
  styleUrl: './button.component.scss',
  templateUrl: './button.component.html',
})
export class ButtonComponent {
  readonly block = input(false);
  readonly disabled = input(false);
  readonly size = input<ButtonSize>('default');
  readonly type = input<ButtonType>('button');
  readonly variant = input<ButtonVariant>('primary');
}
