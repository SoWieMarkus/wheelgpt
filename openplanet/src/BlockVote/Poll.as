namespace BlockVote
{
    namespace Availability
    {
        const string READY = "ready";
        const string MISSING_SCOPE = "missing_scope";
        const string NOT_AFFILIATE = "not_affiliate";
        const string UNAVAILABLE = "unavailable";
        const string INVALID_TOKEN = "invalid_token";
        const string UNREACHABLE = "unreachable";
        const string UNKNOWN = "";

        const dictionary MESSAGES = {
            {INVALID_TOKEN, "WheelGPT does not accept your token. Create a new one on your WheelGPT dashboard and paste it in the plugin settings."},
            {UNREACHABLE, "WheelGPT is not reachable. Check your internet connection or the Backend URL in the plugin settings."},
            {MISSING_SCOPE, "WheelGPT needs permission to create polls. Connect Block Vote on wheelgpt.dev/dashboard."},
            {NOT_AFFILIATE, "Twitch polls are only available for Affiliates and Partners."},
            {UNAVAILABLE, "Block votes are not available on this WheelGPT server."},
            {UNKNOWN, "Checking WheelGPT ..."}
        };
    }

    // The status of the block vote feature from the wheelgpt backend. There a quite a few possible things why the block vote may not be available (missing twitch authentication, not an affiliate, backend is down, invalid token, etc.)
    string availability = Availability::UNKNOWN;

    bool IsReady()
    {
        return Settings_Token.Length > 0 && availability == Availability::READY;
    }

    string UnavailableReason()
    {
        if (Settings_Token.Length == 0) return "Set your WheelGPT token in the plugin settings to start votes.";
        string message = "";
        Availability::MESSAGES.Get(availability, message);
        return message;
    }

    namespace Poll
    {
        namespace HTTP
        {
            const string BLOCK_VOTE = "v1/plugin/block-vote";
            const string START_POLL = "v1/plugin/block-vote/polls";
            const string CANCEL_POLL = "v1/plugin/block-vote/cancel";
        }

        // The limits the API checks when a vote starts (StartBody in internal/blockvote/handler.go).
        const uint MIN_REQUIRED_POLL_OPTIONS = 2;
        const uint MAX_POLL_OPTIONS = 5;
        const int MIN_VOTE_SECONDS = 15;
        const int MAX_VOTE_SECONDS = 300;

        namespace PollState
        {
            const string RUNNING = "running";
            const string FINISHED = "finished";
            const string CANCELLED = "cancelled";
        }

        class Option
        {
            string id;
            string name;
            // Readable category, e.g. "Road Tech". Empty if the block is unknown.
            string category;
            int votes = 0;

            Option(const string &in id, const string &in name, const string &in category)
            {
                this.id = id;
                this.name = name;
                this.category = category;
            }

            // The answer in the Twitch poll: "Road Tech Checkpoint", so blocks with the same name differ.
            string PollName()
            {
                if (category.Length == 0) return name;
                return category + " " + name;
            }

            // The option as the API expects it when a vote starts.
            Json::Value ToJson()
            {
                Json::Value json = Json::Object();
                json["id"] = id;
                json["name"] = PollName();
                return json;
            }
        }

        // A block vote on the server, run as a Twitch poll. Read from the API response.
        class Snapshot
        {
            int id;
            // running | finished | cancelled
            string state;
            array<Option@> options;
            int totalVotes;
            // Index into options, or -1.
            int winner = -1;
            uint remainingMs;
            // Time::Now when the poll was read, to count remainingMs down.
            uint readAt;
            // Length of the vote, for the time-left bar.
            uint durationMs;

            Snapshot(Json::Value@ json)
            {
                id = json["id"];
                string s = json["state"];
                state = s;
                auto list = json["options"];
                for (uint i = 0; i < list.Length; i++)
                {
                    string optionId = list[i]["id"];
                    string name = list[i]["name"];
                    auto b = Inventory::Find(optionId);
                    // Known blocks keep the short name; the server has the poll name with the category.
                    Option@ o;
                    if (b is null) @o = Option(optionId, name, "");
                    else @o = b.ToOption();
                    o.votes = list[i]["votes"];
                    options.InsertLast(o);
                }
                totalVotes = json["totalVotes"];
                if (json.HasKey("winner")) winner = json["winner"];
                remainingMs = uint(int(json["remainingMs"]));
                readAt = Time::Now;
                durationMs = remainingMs;
            }

            Option@ Winner()
            {
                if (winner < 0 || uint(winner) >= options.Length) return null;
                return options[winner];
            }

            string Percent(int votes)
            {
                if (totalVotes <= 0) return "0%";
                return int(Math::Round(100.0f * float(votes) / float(totalVotes))) + "%";
            }

            uint RemainingMs()
            {
                uint elapsed = Time::Now - readAt;
                return elapsed >= remainingMs ? 0 : remainingMs - elapsed;
            }

            uint RemainingSeconds()
            {
                return (RemainingMs() + 999) / 1000;
            }

            // Time left of the running vote, 1 at the start, 0 at the end.
            float RemainingFraction()
            {
                if (durationMs == 0) return 0;
                return float(RemainingMs()) / float(durationMs);
            }

            bool IsRunning()
            {
                return state == PollState::RUNNING;
            }
        }

        // The latest poll on the server, mirrored from the API. null before the first one.
        Snapshot@ current = null;

        bool busy = false;
        bool fetchNow = true;

        // Stores the poll the API sent. When it is the one we saw running before and it has just ended, the winner becomes the pending pick.
        void Apply(Json::Value@ json)
        {
            if (json is null || json.GetType() != Json::Type::Object)
            {
                @current = null;
                return;
            }
            Snapshot@ previous = current;
            @current = Snapshot(json);

            bool samePoll = previous !is null && previous.id == current.id;
            // The first fetch knows the full length of the vote; keep it for the time-left bar.
            if (samePoll && previous.durationMs > current.durationMs) current.durationMs = previous.durationMs;

            // Remembered in a setting instead of comparing with previous, so a vote that ends while the game is closed is still picked up.
            if (current.IsRunning())
            {
                Setting_BlockVote_RunningPollId = current.id;
                return;
            }
            if (current.id == Setting_BlockVote_RunningPollId)
            {
                Setting_BlockVote_RunningPollId = -1;
                OnEnded();
            }
        }

        void OnEnded()
        {
            if (current.state == PollState::FINISHED && current.Winner() !is null)
            {
                @Winner::pending = current.Winner();
                @Winner::last = Winner::pending;
                UI::ShowNotification(NOTIFICATION_TITLE, "Chat picked: " + Winner::pending.name);
            }
            else if (current.state == PollState::CANCELLED)
            {
                UI::ShowNotification(NOTIFICATION_TITLE, "The vote was cancelled.");
            }
        }

        void Fetch()
        {
            if (Settings_Token.Length == 0)
            {
                availability = Availability::UNKNOWN;
                return;
            }
            auto res = RequestJsonAsync(Net::HttpMethod::Get, HTTP::BLOCK_VOTE);
            if (res.code == 401)
            {
                availability = Availability::INVALID_TOKEN;
                return;
            }
            if (res.code == 0)
            {
                availability = Availability::UNREACHABLE;
                return;
            }
            if (!res.Success() || res.body is null)
            {
                DebugPrint("Block Vote: fetch failed (" + res.code + ").");
                return;
            }
            string st = res.body["status"];
            availability = st;
            if (res.body.HasKey("poll")) Apply(res.body["poll"]);
            else @current = null;
        }

        void Start()
        {
            if (busy || Candidates::list.Length < MIN_REQUIRED_POLL_OPTIONS) return;
            busy = true;
            Json::Value body = Json::Object();
            Json::Value options = Json::Array();
            for (uint i = 0; i < Candidates::list.Length; i++) options.Add(Candidates::list[i].ToJson());
            body["options"] = options;
            body["durationSeconds"] = Setting_BlockVote_Duration;
            auto res = RequestJsonAsync(Net::HttpMethod::Post, HTTP::START_POLL, body);
            busy = false;
            if (!res.Success())
            {
                UI::ShowNotification(Icons::ExclamationTriangle + " " + NOTIFICATION_TITLE, res.Detail(), ERROR_COLOR, 8000);
                fetchNow = true;
                return;
            }
            @Winner::pending = null;
            @Winner::last = null;
            Preview::Stop();
            Candidates::Clear();
            Apply(res.body);
        }

        void Cancel()
        {
            if (busy) return;
            busy = true;
            auto res = RequestJsonAsync(Net::HttpMethod::Post, HTTP::CANCEL_POLL);
            busy = false;
            if (!res.Success() && res.code != 404)
            {
                UI::ShowNotification(Icons::ExclamationTriangle + " " + NOTIFICATION_TITLE, res.Detail(), ERROR_COLOR);
            }
            fetchNow = true;
        }

        bool IsRunning()
        {
            return current !is null && current.IsRunning();
        }
    }
}
