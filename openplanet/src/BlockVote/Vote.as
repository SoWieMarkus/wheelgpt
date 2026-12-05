namespace BlockVote
{
    namespace Candidates
    {
        // Candidates rolled locally, not sent yet.
        array<BlockVote::Poll::Option@> list;

        array<string> Ids()
        {
            array<string> ids;
            for (uint i = 0; i < list.Length; i++) ids.InsertLast(list[i].id);
            return ids;
        }

        void Roll()
        {
            // Fresh status before "Start vote" (token, permission, live).
            Poll::fetchNow = true;
            list.RemoveRange(0, list.Length);
            Preview::queue.RemoveRange(0, Preview::queue.Length);
            for (int i = 0; i < Setting_BlockVote_Options; i++)
            {
                auto b = Inventory::Random(Ids());
                if (b is null) break;
                list.InsertLast(b.ToOption());
            }
            if (list.Length < Poll::MIN_REQUIRED_POLL_OPTIONS)
            {
                UI::ShowNotification(NOTIFICATION_TITLE, "Not enough blocks, allow more categories.");
            }
            if (Setting_BlockVote_AutoPreshow) Preview::All();
        }

        void Reroll(uint slot)
        {
            if (slot >= list.Length) return;
            auto b = Inventory::Random(Ids());
            if (b is null)
            {
                UI::ShowNotification(NOTIFICATION_TITLE, "No other blocks left, allow more categories.");
                return;
            }
            @list[slot] = b.ToOption();
            // A manual reroll puts the new block on the cursor right away, ahead of a running preview.
            int queued = Preview::queue.Find(slot);
            if (queued >= 0) Preview::queue.RemoveAt(queued);
            Editor::SetCursor(b.id);
            if (Preview::running) Preview::index = slot;
        }

        void Clear()
        {
            list.RemoveRange(0, list.Length);
            Preview::queue.RemoveRange(0, Preview::queue.Length);
        }
    }

    namespace Winner
    {
        // The winner, waiting to be put on the cursor.
        BlockVote::Poll::Option@ pending = null;
        // The block chat won last. Kept after it was selected, so some maybe not so talented streamers (granadyy) can select it again after picking another block by accident.
        BlockVote::Poll::Option@ last = null;

        void Apply()
        {
            if (pending is null) return;
            if (Editor::SetCursor(pending.id))
            {
                @pending = null;
                return;
            }
            // Not in the editor (anymore): try again later.
            if (Editor::GetMapType() is null) return;
            // The block does not exist here, e.g. another environment. Tell once instead of retrying every loop.
            UI::ShowNotification(Icons::ExclamationTriangle + " " + NOTIFICATION_TITLE, pending.name + " is not available in this editor.", ERROR_COLOR);
            @pending = null;
        }

        // Puts the last winner on the cursor again.
        void SelectLast()
        {
            if (last is null) return;
            Editor::SetCursor(last.id);
        }

        void TryAutoApply()
        {
            // Waits for a running preview, so it does not overwrite the winner.
            if (pending is null || Preview::running || !Setting_BlockVote_AutoSelectWinner) return;
            Apply();
        }
    }
}
