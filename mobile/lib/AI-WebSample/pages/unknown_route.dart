import 'package:material_ui/material_ui.dart';
import 'package:fit_zone_manager/AI-WebSample/app_router.dart';

class UnknownRoutePage extends StatelessWidget {
  const UnknownRoutePage({super.key});
  @override
  Widget build(BuildContext context) => Scaffold(
    body: Center(
      child: FilledButton(
        onPressed: () =>
            Navigator.of(context).pushReplacementNamed(AppRoute.home.path),
        child: const Text('Go home'),
      ),
    ),
  );
}
