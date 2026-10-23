import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";

// sem `globals` do Vitest, a Testing Library não desmonta sozinha entre os testes
afterEach(cleanup);
