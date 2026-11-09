import { Button } from "@/ui/button";

import { useEscritasDeCampo } from "../api/campos";
import { useLixeira, useRestaurarNo, type ItemLixeira } from "../api/estrutura";
import { useReler } from "../api/comum";
import { formatarData } from "../datas";
import { CabecalhoDoCadastro, ListaDoCadastro } from "./cadastros/partes-do-cadastro";
import { ErroPerto, mensagemDoErro } from "./erro-perto";

const TIPO: Record<ItemLixeira["tipo"], string> = {
  espaco: "Espaço",
  pasta: "Pasta",
  lista: "Lista",
  campo: "Campo",
};

export function prazoDaLimpeza(dias: number): string {
  if (dias <= 0) return "apaga hoje";
  return dias === 1 ? "resta 1 dia" : `restam ${dias} dias`;
}

// o que foi apagado nos últimos 30 dias (055-A2, A DEFINIR 6); depois disso a limpeza apaga de verdade
export function Lixeira({ aoFechar }: { aoFechar: () => void }) {
  const lixeira = useLixeira();
  return (
    <section aria-label="Lixeira" className="flex max-w-3xl flex-col gap-4">
      <CabecalhoDoCadastro titulo="Lixeira" aoFechar={aoFechar} />
      <p className="text-[13px] text-texto-2">
        Espaços, pastas, listas e campos apagados ficam aqui por 30 dias antes da limpeza
        automática.
      </p>
      <ListaDoCadastro
        consulta={lixeira}
        carregando="Carregando a lixeira"
        erro="Não foi possível carregar a lixeira."
        vazio="A lixeira está vazia."
      >
        {(itens) =>
          itens.map((item) => <LinhaDaLixeira key={`${item.tipo}:${item.id}`} item={item} />)
        }
      </ListaDoCadastro>
    </section>
  );
}

// campo restaura pela rota da 055-C; espaço, pasta e lista pela do nó
function useRestaurar() {
  const no = useRestaurarNo();
  const { restaurar: campo } = useEscritasDeCampo();
  const reler = useReler();
  const restaurar = (item: ItemLixeira) => {
    if (item.tipo === "campo") return campo.mutate(item.id, { onSuccess: reler });
    no.mutate({ tipo: item.tipo, id: item.id });
  };
  return { restaurar, pendente: no.isPending || campo.isPending, erro: no.error ?? campo.error };
}

function LinhaDaLixeira({ item }: { item: ItemLixeira }) {
  const { restaurar, pendente, erro } = useRestaurar();
  return (
    <li className="flex flex-col gap-1 border-b px-3 py-2 text-[13px] last:border-b-0">
      <div className="flex items-center gap-3">
        <span className="w-14 shrink-0 text-xs text-muted-foreground">{TIPO[item.tipo]}</span>
        <span className="min-w-0 flex-1 truncate font-medium">{item.nome}</span>
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
          Apagado em {formatarData(item.apagadoEm, false)}
        </span>
        <span className="w-24 shrink-0 text-right text-xs text-texto-2 tabular-nums">
          {prazoDaLimpeza(item.diasRestantes)}
        </span>
        <Button
          variante="contorno"
          className="h-8"
          disabled={pendente}
          aria-label={`Restaurar ${item.nome}`}
          onClick={() => restaurar(item)}
        >
          Restaurar
        </Button>
      </div>
      <ErroPerto texto={mensagemDoErro(erro)} />
    </li>
  );
}
