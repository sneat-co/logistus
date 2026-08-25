import {
  Component,
  OnChanges,
  SimpleChanges,
  inject,
  input,
  model,
} from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule } from '@angular/forms';
import {
  IonButton,
  IonButtons,
  IonCard,
  IonIcon,
  IonInput,
  IonItem,
  IonItemDivider,
  IonLabel,
  IonSpinner,
} from '@ionic/angular';
import { CountryFlagPipe } from '@sneat/components';
import { excludeUndefined } from '@sneat/core';
import {
  ContactsSelectorService,
  IContactSelectorOptions,
} from '@sneat/extension-contactus-ui';
import { ErrorLogger, IErrorLogger } from '@sneat/core';
import {
  IAddOrderShippingPointRequest,
  IDeleteCounterpartyRequest,
  ILogistOrderContext,
  IOrderCounterparty,
  ISetOrderCounterpartiesRequest,
} from '../../dto';
import { LogistOrderService } from '../../services';
import { DispatchPointComponent } from './dispatch-point.component';

@Component({
  selector: 'sneat-order-dispatcher',
  templateUrl: './dispatcher.component.html',
  imports: [
    DispatchPointComponent,
    IonItem,
    IonLabel,
    IonButtons,
    IonButton,
    IonIcon,
    IonSpinner,
    IonInput,
    ReactiveFormsModule,
    IonItemDivider,
    CountryFlagPipe,
    IonCard,
  ],
})
export class DispatcherComponent implements OnChanges {
  private readonly errorLogger = inject<IErrorLogger>(ErrorLogger);
  private readonly contactSelectorService = inject(ContactsSelectorService);
  private readonly ordersService = inject(LogistOrderService);

  readonly order = model<ILogistOrderContext>();
  readonly counterparty = input<IOrderCounterparty>();
  readonly orderDispatchers = input<readonly IOrderCounterparty[]>();

  locations?: IOrderCounterparty[];

  deleting = false;

  refNumber = new FormControl<string>('');
  // specialInstructions = new FormControl<string>('');

  form = new FormGroup({
    refNumber: this.refNumber,
    // specInstructions: this.specialInstructions,
  });

  saving = false;

  protected readonly counterpartyKey = (i: number, c: IOrderCounterparty) =>
    `${c.contactID}&${c.role}`;

  cancelChanges(): void {
    this.form.reset();
    this.setOrder(true);
  }

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['order'] || changes['counterparty']) {
      this.setOrder(!!changes['counterparty']);
    }
  }

  private setOrder(counterpartyChanged: boolean): void {
    const counterparty = this.counterparty();
    const contactID = counterparty?.contactID;
    this.locations = this.order()?.dbo?.counterparties?.filter(
      (l) => l.parent?.contactID === contactID,
    );
    if (counterpartyChanged && !this.refNumber.dirty) {
      this.refNumber.setValue(counterparty?.refNumber || '');
      // this.specialInstructions.setValue(this.counterparty?.specialInstructions || '');
    }
  }

  addShippingPoint(event: Event): void {
    event.stopPropagation();
    event.preventDefault();
    const space = this.order()?.space;
    if (!space) {
      this.errorLogger.logError(
        'ContactInputComponent.openContactSelector(): team is required',
        undefined,
      );
      return;
    }
    const dispatcher = this.counterparty();
    if (!dispatcher) {
      alert('dispatcher is required');
      return;
    }
    const selectorOptions: IContactSelectorOptions = {
      componentProps: {
        space: space,
        contactRole: 'dispatch_point',
        contactType: 'location',
        parentRole: 'dispatcher',
        parentContact: {
          id: dispatcher.contactID,
          space,
          brief: {
            type: 'company',
            title: dispatcher.title,
            countryID: dispatcher.countryID,
          },
        },
        excludeContacts: this.orderDispatchers()?.map((c) => ({
          id: c.contactID,
          space,
        })),
      },
    };
    this.contactSelectorService
      .selectSingleInModal(selectorOptions)
      .then((contact) => {
        console.log(
          'OrderCounterpartiesCardComponent.openContactSelector() contact:',
          contact,
        );
        const orderValue = this.order();
        if (!orderValue?.dbo) {
          alert('Order is not loaded');
          return;
        }
        if (!contact?.brief) {
          alert('Contact is not loaded');
          return;
        }
        const space = orderValue.space;
        // const counterparty: IOrderCounterparty = {
        // 	contactID: contact.id,
        // 	title: contact.brief.title || contact.id,
        // 	role: 'dispatcher',
        // 	address: contact.brief.address,
        // 	countryID: contact.brief.address?.countryID || '--',
        // };
        const request: IAddOrderShippingPointRequest = {
          spaceID: space.id,
          orderID: orderValue.id,
          tasks: ['load'],
          locationContactID: contact.id,
        };
        this.ordersService.addShippingPoint(space, request).subscribe({
          next: (order) => {
            this.order.set({ ...order, space: this.order()?.space || space });
          },
          error: (e) => {
            this.errorLogger.logError(
              e,
              'Failed to add shipping point to order',
            );
          },
        });
      })
      .catch(
        this.errorLogger.logErrorHandler('failed to open contact selector'),
      );
  }

  saveChanges(): void {
    const counterparty = this.counterparty();
    const order = this.order();
    if (
      !order ||
      !counterparty?.contactID ||
      !counterparty?.role
    ) {
      return;
    }
    const request: ISetOrderCounterpartiesRequest = {
      spaceID: order.space.id,
      orderID: order.id,
      counterparties: [
        excludeUndefined({
          contactID: counterparty.contactID,
          role: counterparty.role,
          refNumber: this.refNumber.value || undefined,
          // specialInstructions: this.specialInstructions.value || undefined,
        }),
      ],
    };
    this.saving = true;
    this.form.disable();
    this.ordersService.setOrderCounterparties(request).subscribe({
      next: () => {
        this.form.markAsPristine();
      },
      error: (err) => {
        this.errorLogger.logError(err, 'Failed to save dispatcher');
      },
      complete: () => {
        this.saving = false;
        this.form.disable();
      },
    });
  }

  deleteDispatcher(): void {
    const counterparty = this.counterparty();
    const order = this.order();
    if (!order || !counterparty) {
      return;
    }
    const request: IDeleteCounterpartyRequest = {
      spaceID: order?.space?.id,
      orderID: order.id,
      contactID: counterparty?.contactID,
      role: 'dispatcher',
    };
    this.deleting = true;
    this.ordersService.deleteCounterparty(request).subscribe({
      // eslint-disable-next-line @typescript-eslint/no-empty-function
      next: () => {},
      error: (err) => {
        this.errorLogger.logError(err, 'Failed to delete dispatcher');
        this.deleting = false;
      },
    });
  }
}
