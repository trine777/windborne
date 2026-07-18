/**
 * 认证表单 zod 规则（INTERACTION_SPEC §1.1/§1.2/§1.5/§1.6，与后端 D2/ValidationError 同源手写）。
 */
import { z } from "zod";

/** SECURITY_DESIGN：最小 10 / 最长 256，NIST 风格无复杂度规则 */
export const password = z
  .string()
  .min(10, "auth.validationPasswordMin")
  .max(256, "auth.validationPasswordMax");

const EMAIL_RE = /^\S+@\S+\.\S+$/;

/**
 * ✅R3（SECURITY_DESIGN S11.1，裁决 2026-06-13「取消手机号登录」）：注册标识仅限邮箱——
 * 标识即找回通道，v0.2 只有邮件通道。前端 zod + 后端 Register ValidationError 双闸；
 * 登录与注册均为邮箱标识；格式校验只验证语法，不泄露邮箱是否已注册。
 */
export const providerUid = z
  .string()
  .trim()
  .max(254, "auth.validationAccountMax")
  .refine((v) => EMAIL_RE.test(v), "auth.validationEmailFormat");

/** §1.1 注册 */
export const registerSchema = z
  .object({
    provider_uid: providerUid,
    credential: password,
    confirm: z.string(),
    email_verification_code: z
      .string()
      .trim()
      .regex(/^\d{6}$/, "auth.validationCodeSixDigits"),
    accept_terms: z.boolean().refine(Boolean, "auth.validationTermsRequired"),
  })
  .refine((v) => v.confirm === v.credential, {
    path: ["confirm"],
    message: "auth.validationPasswordsMismatch",
  });
export type RegisterForm = z.infer<typeof registerSchema>;

/** §1.2 登录：邮箱语法前置校验；存在性仍由后端统一 AuthFailed 防枚举。 */
export const loginSchema = z.object({
  provider_uid: z
    .string()
    .trim()
    .min(1, "auth.validationAccountRequired")
    .max(254, "auth.validationAccountMax")
    .refine((v) => EMAIL_RE.test(v), "auth.validationEmailFormat"),
  password: z.string().min(1, "auth.validationPasswordRequired"),
});
export type LoginForm = z.infer<typeof loginSchema>;

/** §1.5 改密 */
export const changePasswordSchema = z
  .object({
    old_password: z.string().min(1, "auth.validationCurrentPasswordRequired"),
    new_password: password,
    confirm: z.string(),
  })
  .refine((v) => v.confirm === v.new_password, {
    path: ["confirm"],
    message: "auth.validationPasswordsMismatch",
  })
  .refine((v) => v.new_password !== v.old_password, {
    path: ["new_password"],
    message: "auth.validationNewPasswordDifferent",
  });
export type ChangePasswordForm = z.infer<typeof changePasswordSchema>;

/** §1.6 第一步：请求重置码（✅R2-3，邮箱自助链；恒 200 防枚举） */
export const forgotSchema = z.object({
  provider_uid: z
    .string()
    .trim()
    .min(1, "auth.validationRegisteredEmailRequired")
    .refine((v) => EMAIL_RE.test(v), "auth.validationValidEmailRequired"),
});
export type ForgotForm = z.infer<typeof forgotSchema>;

/** §1.6 第二步：重置码兑换（✅裁决 M5） */
export const resetSchema = z.object({
  one_time_token: z.string().trim().min(1, "auth.validationResetCodeRequired"),
  new_password: password,
});
export type ResetForm = z.infer<typeof resetSchema>;
