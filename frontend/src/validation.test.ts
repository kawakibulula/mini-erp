import { describe, expect, it } from "vitest";
import { parseInteger, validateOrder } from "./validation";

describe("parseInteger", () => {
  it("accepts whole quantities and free products", () => {
    expect(parseInteger("3", 1)).toBe(3);
    expect(parseInteger("0", 0)).toBe(0);
  });

  it.each(["", "0", "-1", "2.5", "1e3", "2147483648"])(
    "rejects invalid quantity %s",
    (value) => {
      expect(parseInteger(value, 1)).toBeNull();
    },
  );
});

describe("validateOrder", () => {
  it("trims inputs and converts quantities", () => {
    expect(validateOrder(" Customer ", [{ sku: " BOX-S ", qty: "2" }])).toEqual(
      {
        input: { customer: "Customer", items: [{ sku: "BOX-S", qty: 2 }] },
      },
    );
  });

  it("rejects empty orders and duplicate SKUs", () => {
    expect(validateOrder("Customer", [])).toHaveProperty("error");
    expect(
      validateOrder("Customer", [
        { sku: "A", qty: "1" },
        { sku: " A ", qty: "2" },
      ]),
    ).toEqual({ error: "SKU A appears more than once." });
  });
});
