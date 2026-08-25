import { TitleCasePipe } from '@angular/common';
import { Component, EventEmitter, Output, input } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonCard,
  IonInput,
  IonItem,
  IonItemDivider,
  IonLabel,
  IonSegment,
  IonSegmentButton,
} from '@ionic/angular';
import { IContactContext } from '@sneat/extension-contactus-contract';
import { ContactInputComponent } from '@sneat/extension-contactus-ui';
import { ILogistOrderContext } from '../../dto';

export type SegmentEndpointType = 'port' | 'dispatcher';

@Component({
  selector: 'sneat-segment-counterparty',
  templateUrl: './segment-counterparty.component.html',
  imports: [
    IonCard,
    IonItemDivider,
    IonLabel,
    IonSegment,
    TitleCasePipe,
    FormsModule,
    IonSegmentButton,
    ContactInputComponent,
    IonItem,
    IonInput,
  ],
})
export class SegmentCounterpartyComponent {
  readonly endpointDirection = input<'from' | 'to'>();
  readonly order = input<ILogistOrderContext>();
  readonly endpointType = input<SegmentEndpointType>();
  readonly readonly = input(false);

  readonly contact = input<IContactContext>();
  @Output() readonly contactChange = new EventEmitter<IContactContext>();

  readonly date = input('');
  @Output() readonly dateChange = new EventEmitter<string>();

  readonly refNumber = input('');
  @Output() readonly refNumberChange = new EventEmitter<string>();

  @Output() readonly endpointTypeChange =
    new EventEmitter<SegmentEndpointType>();

  onEndpointTypeChanged(event: Event): void {
    const ce = event as CustomEvent;
    if (!ce.detail.value) {
      return; // Prevent emitting on initial load
    }
    this.endpointTypeChange.emit(ce.detail.value);
  }

  onContactChanged(contact?: IContactContext): void {
    this.contactChange.emit(contact);
  }

  onDateChanged(date: string): void {
    this.dateChange.emit(date);
  }

  onRefNumberChanged(refNumber: string): void {
    this.refNumberChange.emit(refNumber);
  }
}
