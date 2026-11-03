import { Button } from "@/ui/button";

import type { Modalidade } from "../api/agendar";

interface Props {
  quando: string;
  endereco: string;
  marcando: boolean;
  aoVoltar: () => void;
  aoConfirmar: (modalidade: Modalidade) => void;
}

export function EscolhaDeModalidade({ quando, endereco, marcando, aoVoltar, aoConfirmar }: Props) {
  return (
    <>
      <button
        type="button"
        onClick={aoVoltar}
        className="mb-4 min-h-12 text-base text-muted-foreground hover:text-foreground"
      >
        Escolher outro horário
      </button>

      <p className="mb-6 border-l-2 border-primary pl-3 text-lg font-medium">{quando}</p>

      <p className="mb-3 text-base font-medium">Como você prefere ser atendido?</p>
      <div className="flex flex-col gap-3">
        <Button
          onClick={() => aoConfirmar("presencial")}
          disabled={marcando}
          className="h-auto min-h-16 flex-col items-start gap-0.5 py-3 text-left text-base whitespace-normal"
        >
          Vou até o escritório
          <span className="text-sm font-normal opacity-90">{endereco}</span>
        </Button>
        <Button
          variante="contorno"
          onClick={() => aoConfirmar("telefone")}
          disabled={marcando}
          className="h-auto min-h-16 flex-col items-start gap-0.5 py-3 text-left text-base whitespace-normal"
        >
          Prefiro por telefone
          <span className="text-sm font-normal text-muted-foreground">
            A equipe liga no seu WhatsApp
          </span>
        </Button>
      </div>

      {marcando && <Marcando />}
    </>
  );
}

function Marcando() {
  return (
    <p role="status" className="mt-4 text-base text-muted-foreground">
      Marcando seu horário...
    </p>
  );
}
