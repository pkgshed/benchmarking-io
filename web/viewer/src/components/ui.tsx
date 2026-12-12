// The controls that the page builds from Kobalte: hints for buttons and
// links that show only an icon, menus of actions, and selects. The other
// components use these and never Kobalte itself, so the library stays
// replaceable.

import { DropdownMenu } from '@kobalte/core/dropdown-menu';
import { Select } from '@kobalte/core/select';
import { Tooltip, type TooltipTriggerRenderProps } from '@kobalte/core/tooltip';
import Check from '@lucide/solid/icons/check';
import ChevronDown from '@lucide/solid/icons/chevron-down';
import Ellipsis from '@lucide/solid/icons/ellipsis';
import type { JSX } from '@solidjs/web';
import { For, omit } from 'solid-js';

// The props that a trigger of Kobalte passes to the element it renders.
// Kobalte sets them all, but the type of an as callback that takes them
// whole would make the caller pass them as well.
type TriggerProps = Partial<TooltipTriggerRenderProps>;

/** The size of an icon in a button, in pixels. */
export const iconSize = 16;

/** A square button that shows only an icon. */
export const iconButton =
  'grid size-7 flex-none cursor-pointer place-items-center rounded-md border-0 bg-transparent p-0 text-ink-2 hover:bg-wash hover:text-ink-1';

// Menus, selects and hints float above the app bar.
const floating = 'z-50 rounded-lg border border-solid border-edge bg-surface text-ink-1 shadow-lg';

// An entry of a menu or a select, marked while the pointer or the keyboard is on it.
const entry =
  'flex cursor-pointer select-none items-center gap-2 rounded-md px-2 py-1.5 outline-none data-[highlighted]:bg-wash';

// A hint appears soon after the pointer rests on its button.
const hintTiming = { openDelay: 300, closeDelay: 0, gutter: 6 } as const;

/** Where a hint appears: below its button, or beside it in a column of buttons. */
export type HintSide = 'bottom' | 'right';

function HintContent(props: { readonly label: string }) {
  return (
    <Tooltip.Portal>
      <Tooltip.Content class={[floating, 'px-2 py-1 text-[0.85em]']}>{props.label}</Tooltip.Content>
    </Tooltip.Portal>
  );
}

/**
 * A short hint that names a control of Kobalte which shows only an icon.
 * It appears on hover and on keyboard focus. children renders the
 * control and spreads the props of the trigger on it, which Kobalte
 * merges with its own; the control still needs an aria-label.
 */
export function Hint(props: { readonly label: string; readonly children: (trigger: TriggerProps) => JSX.Element }) {
  return (
    <Tooltip {...hintTiming} placement="bottom">
      <Tooltip.Trigger as={(trigger: TriggerProps) => props.children(trigger)} />
      <HintContent label={props.label} />
    </Tooltip>
  );
}

/**
 * A button that shows only an icon. label names it, as its hint and for
 * assistive technology. The hint appears below it, or on the side.
 */
export function HintedButton(
  props: { readonly label: string; readonly side?: HintSide } & Omit<
    JSX.ButtonHTMLAttributes<HTMLButtonElement>,
    'aria-label' | 'type'
  >,
) {
  const button = omit(props, 'label', 'side');
  return (
    <Tooltip {...hintTiming} placement={props.side ?? 'bottom'}>
      <Tooltip.Trigger {...button} type="button" aria-label={props.label} />
      <HintContent label={props.label} />
    </Tooltip>
  );
}

/**
 * A link that shows only an icon. label names it, as its hint and for
 * assistive technology. The hint appears below it.
 */
export function HintedLink(
  props: { readonly label: string } & Omit<JSX.AnchorHTMLAttributes<HTMLAnchorElement>, 'aria-label'>,
) {
  const link = omit(props, 'label');
  return (
    <Tooltip {...hintTiming} placement="bottom">
      <Tooltip.Trigger as="a" {...link} aria-label={props.label} />
      <HintContent label={props.label} />
    </Tooltip>
  );
}

/** An entry of a menu of actions. */
export interface Action {
  readonly label: string;
  readonly icon: () => JSX.Element;
  readonly perform: () => void;
}

/** A button with an ellipsis that opens a menu of actions. label names the button. */
export function ActionMenu(props: { readonly label: string; readonly actions: readonly Action[] }) {
  return (
    <DropdownMenu placement="bottom-end" gutter={4}>
      <Hint label={props.label}>
        {(trigger) => (
          <DropdownMenu.Trigger {...trigger} class={iconButton} aria-label={props.label}>
            <Ellipsis size={iconSize} aria-hidden="true" />
          </DropdownMenu.Trigger>
        )}
      </Hint>
      <DropdownMenu.Portal>
        <DropdownMenu.Content class={[floating, 'min-w-48 p-1 outline-none']}>
          <For each={props.actions}>
            {(action) => (
              <DropdownMenu.Item class={entry} onSelect={action.perform}>
                <span class="grid text-ink-2" aria-hidden="true">
                  {action.icon()}
                </span>
                {action.label}
              </DropdownMenu.Item>
            )}
          </For>
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu>
  );
}

/** An option of a select: what it stands for, and its name. */
export interface Option {
  readonly id: string;
  readonly title: string;
}

/** A labelled select that shows the chosen option and lists the others. */
export function Choice<T extends Option>(props: {
  readonly label: string;
  readonly options: readonly T[];
  readonly value: T;
  readonly onChange: (option: T) => void;
  readonly class?: string;
}) {
  return (
    <Select<T>
      class={['grid gap-1', props.class]}
      options={[...props.options]}
      optionValue="id"
      optionTextValue="title"
      value={props.value}
      // An option is always chosen, so a select never passes none.
      onChange={(option) => option && props.onChange(option)}
      disallowEmptySelection
      gutter={4}
      sameWidth
      itemComponent={(item) => (
        <Select.Item item={item.item} class={entry}>
          <Select.ItemLabel>{item.item.rawValue.title}</Select.ItemLabel>
          <Select.ItemIndicator class="ml-auto grid">
            <Check size={iconSize} aria-hidden="true" />
          </Select.ItemIndicator>
        </Select.Item>
      )}
    >
      <Select.Label class="text-ink-2">{props.label}</Select.Label>
      <Select.Trigger class="flex cursor-pointer items-center justify-between gap-2 rounded-md border border-solid border-edge bg-surface px-2 py-1 text-left text-ink-1 hover:bg-wash">
        <Select.Value<T>>{(state) => state.selectedOption().title}</Select.Value>
        <Select.Icon class="grid text-ink-2">
          <ChevronDown size={iconSize} aria-hidden="true" />
        </Select.Icon>
      </Select.Trigger>
      <Select.Portal>
        <Select.Content class={[floating, 'p-1']}>
          <Select.Listbox class="m-0 max-h-80 overflow-y-auto p-0 outline-none" />
        </Select.Content>
      </Select.Portal>
    </Select>
  );
}
