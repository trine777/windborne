---
name: presentation-deck-planner
description: >
  Forge Nail – Transform a presentation brief into a complete structured slide
  deck plan with outline, key messages, body content, and speaker notes.
rules:
  - audience: Must tailor language/detail level to specified audience (Ω9)
  - completeness: All slides must have title, key_message, body, speaker_notes
  - uniqueness: Key messages must be unique and logically progressive
  - coherence: Body content must align with key message of each slide
  - actionability: Speaker notes must tell presenter what to say, not repeat body
  - envelope: Output must include full provenance envelope (Ω3)
  - freshness: Include produced_at, expires_at, freshness_class (Π1)
  - omissions: Any missing required field must be declared with reason
steps:
  - accept_brief: Parse and normalize topic, audience, desired_length, tone
  - extract_outline: Generate slide titles in logical order (L→K bridge, with judge)
  - generate_key_messages: One sentence per slide as core idea
  - validate_key_messages: Check uniqueness, flow, tone; retry ×2 on fail
  - enrich_slides: Write body (1-3 paragraphs) and speaker notes per slide (K→L bridge)
  - validate_content: Check non-empty, aligned, notes ≠ body copy; retry ×2 on fail
  - self_audit: Verify Ω1, Ω3, Ω5, Ω7-10, Π1-2 compliance
  - transform: Convert to final JSON schema with meta section
  - deliver: Return structured plan with envelope
failure_modes:
  loop_retry: Force-pass after 2 retries, record warning in envelope.hard_warnings
  audit_block: Block output with escalation message; no partial output
  fatal: Abort with step error message
inputs:
  - name: topic
    type: string
    description: Subject of the presentation
  - name: audience
    type: string
    description: Who the presentation is for
  - name: desired_length
    type: integer
    description: Number of slides
  - name: tone
    type: string
    description: Desired style (e.g., educative & inspirational)
  - name: existing_materials
    type: list of URLs (optional)
    description: Existing documents to extract ideas
