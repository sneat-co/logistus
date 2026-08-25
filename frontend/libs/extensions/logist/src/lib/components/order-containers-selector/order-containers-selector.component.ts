import {
  Component,
  EventEmitter,
  OnChanges,
  OnInit,
  Output,
  SimpleChanges,
  input,
  model,
} from '@angular/core';
import { ILogistOrderContext } from '../../dto/order-dto';
import { IContainer } from './condainer-interface';
import { OrderContainerFormComponent } from './order-container-form.component';

@Component({
  selector: 'sneat-order-containers-selector',
  templateUrl: './order-containers-selector.component.html',
  imports: [OrderContainerFormComponent],
})
export class OrderContainersSelectorComponent implements OnChanges, OnInit {
  readonly order = input.required<ILogistOrderContext | undefined>();
  readonly container = input<IContainer>();
  readonly disabled = input<boolean>();

  protected containers?: IContainer[];

  readonly selectedContainerIDs = model<string[]>([]);
  @Output() selectedContainersChange = new EventEmitter<IContainer[]>();

  protected hasUncheckedContainers(): boolean {
    return !!this.containers?.some((c) => !c.checked);
  }

  onToggled(container: IContainer): void {
    this.containers = this.containers?.map((c) =>
      c.id === container.id ? container : c,
    );
    const selectedContainers = this.containers?.filter((c) => c.checked) || [];
    this.selectedContainerIDs.set(selectedContainers.map((c) => c.id));
    this.selectedContainersChange.emit(selectedContainers);
  }

  ngOnInit(): void {
    // Needed for modal dialog as ngOnChanges is not called for the first change
    this.setContainers();
  }

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['order'] || changes['container']) {
      // const previousOrder = orderChange.previousValue as ILogistOrderContext | undefined;
      this.setContainers();
    }
  }

  private setContainers(): void {
    const container = this.container();
    if (container) {
      this.containers = [container];
      return;
    }
    this.containers = this.order()?.dbo?.containers?.map((c) => ({
      id: c.id,
      type: c.type,
      number: c.number,
      checked: !!this.containers?.find((cc) => cc.id === c.id)?.checked,
    }));
  }
}
