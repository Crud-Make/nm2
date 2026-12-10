import { useAgentesCriados } from "../../api/filtros";
import type { FiltrosDaCaixa } from "../../busca";

interface Props {
  filtros: FiltrosDaCaixa;
  aoMudar: (mudanca: Partial<FiltrosDaCaixa>) => void;
  classe: string;
}

// sem agente criado o filtro não aparece; com o filtro ligado num agente que foi arquivado, fica para poder desligar
export function FiltroDeAgente({ filtros, aoMudar, classe }: Props) {
  const agentes = useAgentesCriados();
  const escolhido = filtros.agente;
  const lista = agentes.data ?? [];
  if (escolhido === undefined && lista.length === 0) return null;
  const foraDaLista =
    escolhido !== undefined && !lista.some((a) => a.id === escolhido);
  return (
    <select
      aria-label="Agente"
      className={classe}
      value={escolhido ?? ""}
      onChange={(evento) =>
        aoMudar({
          agente: evento.target.value === "" ? undefined : evento.target.value,
          conversa: undefined,
        })
      }
    >
      <option value="">Todos os agentes</option>
      {lista.map((agente) => (
        <option key={agente.id} value={agente.id}>
          {agente.nome}
        </option>
      ))}
      {foraDaLista && (
        <option value={escolhido}>
          {agentes.data === undefined ? "Agente escolhido" : "Agente arquivado"}
        </option>
      )}
    </select>
  );
}
