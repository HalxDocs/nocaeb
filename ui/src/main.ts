interface EventRecord {
  seq: number;
  tick: number;
  type: string;
  cause: number | null;
  payload: Record<string, unknown>;
}

const list = document.querySelector<HTMLUListElement>("#events");
const detail = document.querySelector<HTMLPreElement>("#detail");
const input = document.querySelector<HTMLInputElement>("#seq");
const button = document.querySelector<HTMLButtonElement>("#explain");

if (!list || !detail || !input || !button) {
  throw new Error("ui elements are missing");
}

async function load(): Promise<void> {
  const response = await fetch("/api/trace");
  const events = (await response.json()) as EventRecord[];

  list!.replaceChildren();
  for (const event of events) {
    const item = document.createElement("li");
    item.textContent = `#${event.seq} tick=${event.tick} ${event.type}`;
    item.addEventListener("click", () => {
      input!.value = String(event.seq);
      void explain();
    });
    list!.appendChild(item);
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
    .map((event) => `#${event.seq} tick=${event.tick} ${event.type}`)
    .join("\n");
}

button!.addEventListener("click", () => void explain());
void load();
