import { ATALHOS, type Atalho } from "./categorias";
import { Icone } from "./icones";

// spec 090, item 7: abre a aba certa com o tipo já escolhido
export function AtalhosRapidos({ aoEscolher }: { aoEscolher: (a: Atalho) => void }) {
  return (
    <section aria-labelledby="atalhos-titulo" className="pj-superficie rounded-xl p-5">
      <h2 id="atalhos-titulo" className="mb-4 flex items-center gap-3 text-lg font-semibold">
        <Icone nome="barras" classe="size-6 text-[var(--pj-azul-vivo)]" />
        Atalhos Rápidos
      </h2>
      <div className="grid grid-cols-3 gap-3">
        {ATALHOS.map((a) => (
          <button
            key={a.rotulo}
            type="button"
            onClick={() => aoEscolher(a)}
            className="pj-superficie flex h-[88px] flex-col items-center justify-center gap-2 rounded-lg px-1 text-[13px] font-medium hover:border-[var(--pj-azul-vivo)]"
          >
            <Icone nome={a.icone} classe="size-7 text-[var(--pj-azul-vivo)]" />
            {a.rotulo}
          </button>
        ))}
      </div>
    </section>
  );
}
