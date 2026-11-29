interface EventRecord {
  seq: number;
  tick: number;
  type: string;
  cause: number | null;
  payload: Record<string, unknown>;
}

const list = document.querySelector<HTMLUListElement>("#events");
const detail = document.querySelector<HTMLPreElement>("#detail");
const payload = document.querySelector<HTMLPreElement>("#payload");
const input = document.querySelector<HTMLInputElement>("#seq");
const button = document.querySelector<HTMLButtonElement>("#explain");

if (!list || !detail || !payload || !input || !button) {
  throw new Error("ui elements are missing");
}

let events: EventRecord[] = [];
let selected = -1;

function renderList(): void {
  list!.replaceChildren();
  events.forEach((event, index) => {
    const item = document.createElement("li");
    item.textContent = `#${event.seq} tick=${event.tick} ${event.type}`;
    item.addEventListener("click", () => select(index));
    list!.appendChild(item);
  });
}

function select(index: number): void {
  if (index < 0 || index >= events.length) {
    return;
  }

  selected = index;
  const event = events[index];
  input!.value = String(event.seq);
  payload!.textContent = JSON.stringify(event.payload, null, 2);

  Array.from(list!.children).forEach((child, childIndex) => {
    child.classList.toggle("selected", childIndex === selected);
  });
}

async function load(): Promise<void> {
  const response = await fetch("/api/trace");
  events = (await response.json()) as EventRecord[];

  renderList();
  if (events.length > 0) {
    select(0);
  }
}

async function explain(): Promise<void> {
  const seq = Number(input!.value);
  if (!Number.isInteger(seq) || seq < 1) {
    detail!.textContent = "Enter an event number.";
    return;
  }

  const response = await fetch(`/api/explain?seq=${seq}`);
  if (!response.ok) {
    detail!.textContent = await response.text();
    return;
  }

  const chain = (await response.json()) as EventRecord[];
  detail!.textContent = chain
    .map((event) => {
      const cause = event.cause === null ? "" : ` cause=#${event.cause}`;
      return `#${event.seq} tick=${event.tick} ${event.type}${cause}`;
    })
    .join("\n");
}

button!.addEventListener("click", () => void explain());

document.addEventListener("keydown", (event: KeyboardEvent) => {
  if (event.key === "ArrowDown") {
    select(Math.min(selected + 1, events.length - 1));
  } else if (event.key === "ArrowUp") {
    select(Math.max(selected - 1, 0));
  } else if (event.key === "Enter") {
    void explain();
  }
});

void load();
