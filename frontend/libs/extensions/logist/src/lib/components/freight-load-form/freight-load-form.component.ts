import {
  Component,
  EventEmitter,
  OnChanges,
  Output,
  SimpleChanges,
  input,
  model,
} from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule } from '@angular/forms';
import {
  IonInput,
  IonItem,
  IonLabel,
  IonTextarea,
} from '@ionic/angular';
import { undefinedIfEmpty } from '@sneat/core';
import { IFreightLoad } from '../../dto';

export class FreightLoadForm {
  numberOfPallets = new FormControl<number>(0);
  grossWeightKg = new FormControl<number>(0);
  volumeM3 = new FormControl<number>(0);
  note = new FormControl<string>('');

  group = new FormGroup({
    numberOfPallets: this.numberOfPallets,
    grossWeightKg: this.grossWeightKg,
    volumeM3: this.volumeM3,
    note: this.note,
  });
}

@Component({
  selector: 'sneat-freight-load-form',
  templateUrl: './freight-load-form.component.html',
  imports: [IonItem, IonLabel, IonInput, ReactiveFormsModule, IonTextarea],
})
export class FreightLoadFormComponent implements OnChanges {
  label = 'TO BE SET';

  readonly operation = input<'pick' | 'drop'>();

  readonly form = input(new FreightLoadForm());

  readonly freightLoad = model<IFreightLoad>();

  @Output() readonly keyUpEnter = new EventEmitter<Event>();

  // @Output() readonly dirtyChange = new EventEmitter<boolean>();

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['operation']) {
      switch (this.operation()) {
        case 'pick':
          this.label = 'To pick';
          break;
        case 'drop':
          this.label = 'To drop';
          break;
        default:
          this.label = 'To be set';
      }
    }
    if (changes['freightLoad']) {
      const freightLoad = this.freightLoad();
      const form = this.form();
      if (!form.numberOfPallets.dirty)
        form.numberOfPallets.setValue(
          freightLoad?.numberOfPallets || null,
        );
      if (!form.grossWeightKg.dirty)
        form.grossWeightKg.setValue(freightLoad?.grossWeightKg || null);
      if (!form.volumeM3.dirty)
        form.volumeM3.setValue(freightLoad?.volumeM3 || null);
      if (!form.note.dirty) {
        form.note.setValue(freightLoad?.note || null);
      }
    }
  }

  onChanged(): void {
    const form = this.form();
    const formValue = this.form();
    const formVal = this.form();
    this.freightLoad.set(undefinedIfEmpty({
      numberOfPallets:
        form.numberOfPallets.value === null
          ? undefined
          : form.numberOfPallets.value,
      grossWeightKg:
        formValue.grossWeightKg.value === null
          ? undefined
          : formValue.grossWeightKg.value,
      volumeM3:
        formVal.volumeM3.value === null
          ? undefined
          : formVal.volumeM3.value,
      note: this.form().note.value || undefined,
    }));
  }
}
