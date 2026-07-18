import { describe, expect, it } from "vitest";
import { registerSchema } from "@/lib/auth/schemas";

const validRegistration = {
  provider_uid: "user@example.com",
  credential: "long-enough-password",
  confirm: "long-enough-password",
  email_verification_code: "123456",
};

describe("registration legal consent", () => {
  it("rejects registration until terms and privacy are accepted", () => {
    const result = registerSchema.safeParse({
      ...validRegistration,
      accept_terms: false,
    });
    expect(result.success).toBe(false);
    if (!result.success) {
      expect(result.error.issues.some((issue) => issue.path[0] === "accept_terms")).toBe(true);
    }
  });

  it("accepts a valid registration with explicit consent", () => {
    expect(
      registerSchema.safeParse({
        ...validRegistration,
        accept_terms: true,
      }).success,
    ).toBe(true);
  });
});
