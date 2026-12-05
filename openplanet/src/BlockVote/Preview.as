namespace BlockVote
{
    namespace Preview
    {
        // Preview: the slots still to show and the one on the cursor now.
        array<int> queue;
        int index = -1;
        bool running = false;
        // Ends the block shown now early, set by a new preview or "Stop preview".
        bool skip = false;

        array<BlockVote::Poll::Option@>@ Options()
        {
            if (Poll::IsRunning()) return Poll::current.options;
            return Candidates::list;
        }

        void Start()
        {
            if (!running) startnew(Loop);
        }

        // Puts one candidate on the cursor for the preview time.
        void Slot(uint slot)
        {
            if (slot >= Options().Length) return;
            queue.RemoveRange(0, queue.Length);
            queue.InsertLast(slot);
            skip = running;
            Start();
        }

        void All()
        {
            queue.RemoveRange(0, queue.Length);
            for (uint i = 0; i < Options().Length; i++) queue.InsertLast(i);
            Start();
        }

        void Stop()
        {
            queue.RemoveRange(0, queue.Length);
            skip = running;
        }

        void Loop()
        {
            running = true;
            while (queue.Length > 0)
            {
                int slot = queue[0];
                queue.RemoveAt(0);
                // Looked up each time: the live options are replaced on every fetch.
                auto options = Options();
                if (slot < 0 || uint(slot) >= options.Length) continue;
                index = slot;
                skip = false;
                Editor::SetCursor(options[slot].id);
                // Wait frame by frame, so a new preview can cut this one short.
                uint until = Time::Now + uint(Setting_BlockVote_PreshowSeconds) * 1000;
                while (Time::Now < until && !skip) yield();
            }
            skip = false;
            index = -1;
            running = false;
        }
    }
}
