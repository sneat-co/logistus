import {
  Component,
  EventEmitter,
  OnChanges,
  Output,
  SimpleChanges,
  inject,
  input,
  model,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  ToastController,
  IonButton,
  IonButtons,
  IonCol,
  IonGrid,
  IonIcon,
  IonInput,
  IonItem,
  IonRow,
  IonSpinner,
} from '@ionic/angular';
import { LogistOrderContactRole, ContactType } from '@sneat/extension-contactus-contract';
import { ErrorLogger, IErrorLogger } from '@sneat/core';
import { ISpaceContext } from '@sneat/space-models';
import { CounterpartyRole } from '../../dto';
import {
  ILogistOrderContext,
  IOrderCounterparty,
  ISetOrderCounterpartiesRequest,
} from '../../dto/order-dto';
import { LogistOrderService } from '../../services';
import { OrderCounterpartyInputComponent } from '../order-counterparty-input/order-counterparty-input.component';

@Component({
  selector: 'sneat-logist-order-counterparty',
  templateUrl: './order-counterparty.component.html',
  imports: [
    IonGrid,
    IonRow,
    IonCol,
    OrderCounterpartyInputComponent,
    IonButtons,
    IonButton,
    IonInput,
    IonItem,
    IonIcon,
    IonSpinner,
    FormsModule,
  ],
})
export class OrderCounterpartyComponent implements OnChanges {
  private readonly errorLogger = inject<IErrorLogger>(ErrorLogger);
  private readonly orderService = inject(LogistOrderService);
  private readonly toastController = inject(ToastController);

  readonly labelPosition = input<'fixed' | 'stacked' | 'floating'>();
  readonly readonly = input(false);
  readonly useColumns = input(true);
  readonly space = input.required<ISpaceContext | undefined>();
  readonly refNumLabel = input('Ref #');

  readonly label = input<string>();

  readonly canChangeContact = input(true);
  readonly counterpartyRole = input<CounterpartyRole>();
  readonly contactType = input<ContactType>('company');
  readonly contactRole = input<LogistOrderContactRole>();

  // We do not need parent contact type as for now it's always 'company' in logist order
  readonly parentRole = input<LogistOrderContactRole>();
  readonly parentType = input<ContactType>('company');

  readonly selectOnly = input(false);
  readonly order = model<ILogistOrderContext>();

  counterparty?: IOrderCounterparty;
  @Output() readonly counterpartyChange =
    new EventEmitter<IOrderCounterparty>();

  refNumber = '';

  isRefNumberChanged = false;

  savingRefNumber = false;

  ngOnChanges(changes: SimpleChanges): void {
    if (
      changes['order'] ||
      (changes['counterpartyRole'] && this.order() && this.counterpartyRole())
    ) {
      this.counterparty = this.order()?.dbo?.counterparties?.find(
        (c) => c.role === this.counterpartyRole(),
      );
      if (!this.isRefNumberChanged) {
        this.refNumber = this.counterparty?.refNumber || '';
      }
    }
  }

  protected onOrderChanged(order?: ILogistOrderContext): void {
    if (!order) {
      return;
    }
    this.setAndEmitOrder(order);
  }

  private setAndEmitOrder(order: ILogistOrderContext): void {
    this.order.set(order);
  }

  protected onRefNumberChanged(_event: Event): void {
    this.isRefNumberChanged =
      (this.counterparty?.refNumber || '') !== this.refNumber;
    if (this.counterparty) {
      this.counterparty = {
        ...this.counterparty,
        refNumber: this.refNumber,
      };
      const order = this.order();
      if (order?.dbo) {
        const i = order.dbo?.counterparties?.findIndex(
          (c) => c.role === this.counterpartyRole(),
        );
        this.order.set({
          ...order,
          dbo: {
            ...order.dbo,
            counterparties:
              i !== undefined && i >= 0 && order.dbo?.counterparties
                ? [
                    ...order.dbo.counterparties.slice(0, i),
                    this.counterparty,
                    ...order.dbo.counterparties.slice(i + 1),
                  ]
                : [...(order.dbo.counterparties || []), this.counterparty],
          },
        });
      }
    }
  }

  protected saveRefNumber(event: Event): void {
    event.stopPropagation();
    event.preventDefault();
    if (!this.isRefNumberChanged) {
      return;
    }
    const space = this.space();
    if (!space) {
      console.error('saveRefNumber(): !this.team');
      return;
    }
    const counterpartyRole = this.counterpartyRole();
    if (!counterpartyRole) {
      this.errorLogger.logError('saveRefNumber(): !this.counterpartyRole');
      return;
    }
    const order = this.order();
    if (!order?.id) {
      this.errorLogger.logError('saveRefNumber(): !this.order.id');
      return;
    }
    if (!this.counterparty?.contactID) {
      this.errorLogger.logError(
        'saveRefNumber(): !this.counterparty.contactID',
      );
      return;
    }
    const request: ISetOrderCounterpartiesRequest = {
      spaceID: space?.id,
      orderID: order?.id,
      counterparties: [
        {
          role: counterpartyRole,
          contactID: this.counterparty?.contactID,
          refNumber: this.refNumber || ' ',
        },
      ],
    };
    this.savingRefNumber = true;
    this.orderService.setOrderCounterparties(request).subscribe({
      next: (/*counterparty*/) => {
        // console.log("saveRefNumber(): counterparty:", counterparty);
        // this.counterparty = counterparty;
        this.savingRefNumber = false;
        this.isRefNumberChanged = false;
      },
      error: (err) => {
        this.savingRefNumber = false;
        this.errorLogger.logError(err, 'Failed to save reference number');
      },
    });
  }

  protected cancelRefNumberChanges(event: Event): void {
    event.stopPropagation();
    event.preventDefault();
    this.refNumber = this.counterparty?.refNumber || '';
    this.isRefNumberChanged = false;
  }

  protected copyRefNumberToClipboard(event: Event): void {
    event.stopPropagation();
    event.preventDefault();
    const text = this.refNumber;
    if (text) {
      navigator.clipboard
        .writeText(text)
        .then(() => {
          this.toastController
            .create({
              message: 'Reference number copied to clipboard: ' + text,
              duration: 1500,
            })
            .then((toast) => toast.present());
        })
        .catch((err) =>
          alert('Error copying order number to clipboard: ' + err),
        );
    }
  }
}
