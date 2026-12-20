import { ATALHOS, type Atalho } from "./categorias";
import { Icone } from "./icones";

// spec 090, item 7: abre a aba certa com o tipo já escolhido
export function AtalhosRapidos({ aoEscolher }: { aoEscolher: (a: Atalho) => void }) {
  return (
    <section
      aria-labelledby="atalhos-titulo"
      className="pj-superficie flex flex-col rounded-xl p-3"
    >
      <h2
        id="atalhos-titulo"
        className="mb-2 flex h-7 items-center gap-2 text-[15px] font-semibold"
      >
        <Icone nome="barras" classe="size-5 text-[var(--pj-azul-vivo)]" />
        Atalhos Rápidos
      </h2>
      <div className="grid flex-1 grid-cols-3 grid-rows-2 gap-2">
        {ATALHOS.map((a) => (
          <button
            key={a.rotulo}
            type="button"
            onClick={() => aoEscolher(a)}
            className="pj-superficie flex min-h-16 flex-col items-center justify-center gap-1.5 rounded-lg px-1 text-xs font-medium hover:border-quente"
          >
            <span className="grid size-7 place-items-center rounded-md bg-quente-suave text-quente-texto">
              <Icone nome={a.icone} classe="size-4" />
            </span>
            {a.rotulo}
          </button>
        ))}
      </div>
    </section>
  );
}
