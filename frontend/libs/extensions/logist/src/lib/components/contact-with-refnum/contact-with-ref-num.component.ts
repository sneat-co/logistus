import { Component, EventEmitter, Output, input } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonCol,
  IonGrid,
  IonInput,
  IonItem,
  IonRow,
} from '@ionic/angular';
import {
  ContactRole,
  ContactType,
  IContactContext,
} from '@sneat/extension-contactus-contract';
import { ContactInputComponent } from '@sneat/extension-contactus-ui';
import { ILogistOrderContext } from '../../dto';

@Component({
  selector: 'sneat-contact-with-ref-num',
  templateUrl: './contact-with-ref-num.component.html',
  imports: [
    IonGrid,
    IonRow,
    IonCol,
    ContactInputComponent,
    IonItem,
    IonInput,
    FormsModule,
  ],
})
export class ContactWithRefNumComponent {
  readonly readonly = input(false);
  readonly contactColSize = input(8);
  readonly order = input<ILogistOrderContext>();
  readonly contactType = input<ContactType>();
  readonly contactRole = input<ContactRole>();

  readonly contact = input<IContactContext>();
  @Output() readonly contactChange = new EventEmitter<
    undefined | IContactContext
  >();

  readonly refNumber = input('');
  @Output() readonly refNumberChange = new EventEmitter<string>();

  get refNumberColSize(): number {
    return 12 - this.contactColSize();
  }

  protected onRefNumberChange(refNumber: string): void {
    this.refNumberChange.emit(refNumber);
  }

  protected onContactChanged(contact?: IContactContext): void {
    this.contactChange.emit(contact);
  }
}
