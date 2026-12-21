import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { FormControl, ReactiveFormsModule } from '@angular/forms';

type FormFieldType = 'email' | 'password' | 'text';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ReactiveFormsModule],
  selector: 'app-form-field',
  styleUrl: './form-field.component.scss',
  templateUrl: './form-field.component.html',
})
export class FormFieldComponent {
  readonly autocomplete = input('');
  readonly control = input.required<FormControl<string>>();
  readonly errorMessage = input('Check this field and try again.');
  readonly externalError = input<string | null>(null);
  readonly inputId = input.required<string>();
  readonly label = input.required<string>();
  readonly placeholder = input('');
  readonly required = input(false);
  readonly type = input<FormFieldType>('text');
}
